package doctor

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	authv1 "k8s.io/api/authorization/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
)

// Checker runs the readiness checks. Every collaborator is replaceable so the
// checks run against fakes; New wires the real ones.
type Checker struct {
	LoadConfig    func(deploy.Target) (*rest.Config, error)
	NewClient     func(*rest.Config) (client.Client, error)
	ServerVersion func(context.Context, *rest.Config) (string, error)
	LookPath      func(string) (string, error)
	CLIVersion    string
	Now           func() time.Time
}

// New returns a Checker using the real kubeconfig, API server and PATH.
func New() *Checker {
	return &Checker{
		LoadConfig: func(t deploy.Target) (*rest.Config, error) { return kube.RestConfig(t.Kubeconfig, t.Context) },
		NewClient:  kube.NewClient,
		ServerVersion: func(_ context.Context, cfg *rest.Config) (string, error) {
			cs, err := kubernetes.NewForConfig(cfg)
			if err != nil {
				return "", err
			}
			v, err := cs.Discovery().ServerVersion()
			if err != nil {
				return "", err
			}
			return v.GitVersion, nil
		},
		LookPath:   exec.LookPath,
		CLIVersion: buildinfo.Version,
		Now:        time.Now,
	}
}

// Run runs all readiness checks against the target with a default Checker.
func Run(ctx context.Context, t deploy.Target) Report { return New().Run(ctx, t) }

func pass(name string, required bool, detail string) Check {
	return Check{Name: name, Passed: true, Required: required, Detail: detail}
}

func fail(name string, required bool, detail string) Check {
	return Check{Name: name, Required: required, Detail: detail}
}

// Run executes every check. Checks that depend on a failed earlier one are
// reported failed with the reason instead of being silently dropped.
func (k *Checker) Run(ctx context.Context, t deploy.Target) Report {
	r := Report{CheckedAt: k.Now().UTC()}
	add := func(c Check) { r.Checks = append(r.Checks, c) }

	cfg, err := k.LoadConfig(t)
	if err != nil {
		add(fail(CheckKubeconfig, true, err.Error()))
		add(k.toolCheck())
		for _, n := range []string{CheckReachable, CheckCredentials, CheckClusterVersion, CheckOperator} {
			add(fail(n, true, "skipped: kubeconfig unusable"))
		}
		add(pass(CheckCompat, false, "skipped: operator unreachable"))
		return r
	}
	add(pass(CheckKubeconfig, true, cfg.Host))

	ver, verr := k.ServerVersion(ctx, cfg)
	if verr != nil {
		add(fail(CheckReachable, true, verr.Error()))
		add(k.toolCheck())
		for _, n := range []string{CheckCredentials, CheckClusterVersion, CheckOperator} {
			add(fail(n, true, "skipped: cluster unreachable"))
		}
		add(pass(CheckCompat, false, "skipped: operator unreachable"))
		return r
	}
	add(pass(CheckReachable, true, cfg.Host))

	c, cerr := k.NewClient(cfg)
	if cerr != nil {
		add(fail(CheckCredentials, true, cerr.Error()))
	} else {
		add(k.credentialsCheck(ctx, c))
	}
	add(k.toolCheck())
	add(k.versionCheck(ver))
	if cerr != nil {
		add(fail(CheckOperator, true, "skipped: no client"))
		add(pass(CheckCompat, false, "skipped: operator unreachable"))
		return r
	}
	op, compat := k.operatorChecks(ctx, c)
	add(op)
	add(compat)
	return r
}

func (k *Checker) toolCheck() Check {
	if p, err := k.LookPath("kubectl"); err == nil {
		return pass(CheckToolPresent, false, p)
	}
	return fail(CheckToolPresent, false, "kubectl not found on PATH; install it to inspect the cluster yourself")
}

func (k *Checker) versionCheck(ver string) Check {
	ok, err := atLeast(ver, MinClusterVersion)
	switch {
	case err != nil:
		return fail(CheckClusterVersion, true, err.Error())
	case !ok:
		return fail(CheckClusterVersion, true, fmt.Sprintf("cluster %s is older than the minimum %s", ver, MinClusterVersion))
	}
	return pass(CheckClusterVersion, true, ver)
}

// credentialsCheck asks the API server (SelfSubjectAccessReview) whether the
// current identity may create namespaces and deployments.
func (k *Checker) credentialsCheck(ctx context.Context, c client.Client) Check {
	for _, a := range []authv1.ResourceAttributes{
		{Verb: "create", Resource: "namespaces"},
		{Verb: "create", Group: "apps", Resource: "deployments", Namespace: deploy.Namespace},
	} {
		review := &authv1.SelfSubjectAccessReview{Spec: authv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &a}}
		if err := c.Create(ctx, review, &client.CreateOptions{}); err != nil {
			return fail(CheckCredentials, true, err.Error())
		}
		if !review.Status.Allowed {
			return fail(CheckCredentials, true, fmt.Sprintf("not allowed to %s %s", a.Verb, a.Resource))
		}
	}
	return pass(CheckCredentials, true, "may create namespaces and deployments")
}

func (k *Checker) operatorChecks(ctx context.Context, c client.Client) (Check, Check) {
	st, err := deploy.InspectClient(ctx, c)
	switch {
	case err != nil:
		return fail(CheckOperator, true, err.Error()), pass(CheckCompat, false, "skipped: operator unreachable")
	case !st.Deployed:
		return fail(CheckOperator, true, "operator not deployed; run `goose operator deploy`"),
			pass(CheckCompat, false, "skipped: operator not deployed")
	case !st.Healthy:
		return fail(CheckOperator, true, fmt.Sprintf("operator not healthy (%d/%d ready)", st.ReadyReplicas, st.Replicas)),
			pass(CheckCompat, false, "skipped: operator not healthy")
	}
	ok, detail := Compatible(k.CLIVersion, st.Version)
	if !ok {
		return pass(CheckOperator, true, st.Version), fail(CheckCompat, true, detail)
	}
	return pass(CheckOperator, true, st.Version), pass(CheckCompat, true, detail)
}
