package verifier

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

const ns = "stganders"

func newVerifier(t *testing.T, objs ...client.Object) (*Engine, *store.Store, string) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	flock := ids.New()
	if _, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{ID: flock, Name: "f", HomeNamespaces: "[]", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flock, ModuleSlug: "m", ModuleTitle: "M", Frame: "coop", Phase: "adventure",
		StartedAt: now, Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus(st)
	c := fake.NewClientBuilder().WithObjects(objs...).Build()
	return New(c, st, bus, scoring.New(st, bus)), st, run.ID
}

func addObjective(t *testing.T, st *store.Store, runID, id, mode string, weight float64, check module.Check) {
	t.Helper()
	if _, err := st.Q.CreateObjective(context.Background(), storegen.CreateObjectiveParams{
		ID: id, RunID: runID, Title: id, Verb: "harden", Verification: mode, State: "pending",
		Weight: weight, Scope: "flock", AssignedRoleIds: "[]", Concepts: "[]", CheckSpec: jsonx.ToString(check),
	}); err != nil {
		t.Fatal(err)
	}
}

func secret(rotated, leaked bool) *corev1.Secret {
	s := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "records-db", Namespace: ns, Annotations: map[string]string{}}}
	if rotated {
		s.Annotations["goose.dev/rotated"] = "true"
	}
	if leaked {
		s.Annotations["goose.dev/leaked"] = "true"
	}
	return s
}

func role(wildcard bool) *rbacv1.Role {
	verbs := []string{"get"}
	if wildcard {
		verbs = []string{"*"}
	}
	return &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{Name: "records-admin", Namespace: ns},
		Rules:      []rbacv1.PolicyRule{{APIGroups: []string{""}, Resources: []string{"pods"}, Verbs: verbs}},
	}
}

func policy(name string) *networkingv1.NetworkPolicy {
	return &networkingv1.NetworkPolicy{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns}}
}

func namespace(pss string) *corev1.Namespace {
	n := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns, Labels: map[string]string{}}}
	if pss != "" {
		n.Labels[podSecurityEnforceLabel] = pss
	}
	return n
}

func workload(nonRoot, privileged bool) *appsv1.Deployment {
	t, f := true, false
	sc := &corev1.SecurityContext{RunAsNonRoot: &f, Privileged: &privileged}
	if nonRoot {
		sc.RunAsNonRoot = &t
	}
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "records-service", Namespace: ns},
		Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "c", SecurityContext: sc}},
		}}},
	}
}

var auditCheck = module.Check{Kind: "securityAudit", Params: map[string]string{
	"namespace": ns, "secret": "records-db", "role": "records-admin",
	"policies": "records-isolation, records-segmentation", "pss": "baseline", "workloads": "records-service",
}}

func TestSecurityAuditComputedFromPosture(t *testing.T) {
	for _, tc := range []struct {
		name     string
		objs     []client.Object
		verified bool
		progress float64
		gapHas   string
	}{
		{"fully hardened passes", []client.Object{secret(true, false), role(false), policy("records-isolation"), policy("records-segmentation"), namespace("restricted"), workload(true, false)}, true, 100, ""},
		{"nothing fixed finds every gap", []client.Object{secret(false, true), role(true), namespace(""), workload(false, true)}, false, 0, "still the leaked credential"},
		{"one gap is partial", []client.Object{secret(true, false), role(false), policy("records-isolation"), namespace("baseline"), workload(true, false)}, false, 83.33, "records-segmentation is missing"},
		{"weak pss named", []client.Object{secret(true, false), role(false), policy("records-isolation"), policy("records-segmentation"), namespace("privileged"), workload(true, false)}, false, 83.33, "pod-security"},
		{"privileged workload named", []client.Object{secret(true, false), role(false), policy("records-isolation"), policy("records-segmentation"), namespace("baseline"), workload(true, true)}, false, 83.33, "privileged"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, _, _ := newVerifier(t, tc.objs...)
			out := e.evaluate(context.Background(), auditCheck)
			if out.Verified != tc.verified {
				t.Fatalf("verified=%v want %v (%+v)", out.Verified, tc.verified, out)
			}
			if out.Progress < tc.progress-0.5 || out.Progress > tc.progress+0.5 {
				t.Errorf("progress %.2f want ~%.2f", out.Progress, tc.progress)
			}
			if !strings.Contains(strings.Join(out.Gaps, "|"), tc.gapHas) {
				t.Errorf("gaps %v missing %q", out.Gaps, tc.gapHas)
			}
		})
	}
}

func TestDeclarationsNeverEarnPoints(t *testing.T) {
	e, st, runID := newVerifier(t)
	ctx := context.Background()
	addObjective(t, st, runID, "decl", "declaration", 1, module.Check{Kind: "declaration"})
	addObjective(t, st, runID, "hybrid", "hybrid", 1, module.Check{Kind: "declaration"})
	res, err := e.VerifyRun(ctx, runID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.AllVerified || res.Verified != 0 {
		t.Fatalf("a bare declaration verified something: %+v", res)
	}
	for _, id := range []string{"decl", "hybrid"} {
		o, _ := st.Q.GetObjective(ctx, id)
		if o.State == "verified" {
			t.Errorf("%s verified from a declaration", id)
		}
	}
}

func TestVerifyRunScoresPartialProgress(t *testing.T) {
	e, st, runID := newVerifier(t, secret(true, false), role(true))
	ctx := context.Background()
	addObjective(t, st, runID, "rotate", "monitoring", 1, module.Check{Kind: "secretRotated", Params: map[string]string{"namespace": ns, "name": "records-db"}})
	addObjective(t, st, runID, "rbac", "monitoring", 1, module.Check{Kind: "rbacTightened", Params: map[string]string{"namespace": ns, "name": "records-admin"}})
	res, _ := e.VerifyRun(ctx, runID, nil)
	if res.Verified != 1 || res.AllVerified {
		t.Fatalf("want 1 of 2 verified: %+v", res)
	}
	o, _ := st.Q.GetObjective(ctx, "rotate")
	if o.State != "verified" || !strings.Contains(o.Evidence, "rotated") {
		t.Errorf("verified objective must carry monitoring evidence: %+v", o)
	}
}

func TestSettleNamesWhatSlipped(t *testing.T) {
	e, st, runID := newVerifier(t, secret(true, false), role(true), policy("records-isolation"))
	ctx := context.Background()
	addObjective(t, st, runID, "rotate", "monitoring", 1, module.Check{Kind: "secretRotated", Params: map[string]string{"namespace": ns, "name": "records-db"}})
	addObjective(t, st, runID, "rbac", "monitoring", 1, module.Check{Kind: "rbacTightened", Params: map[string]string{"namespace": ns, "name": "records-admin"}})
	addObjective(t, st, runID, "audit", "hybrid", 1, auditCheck)
	addObjective(t, st, runID, "decl", "declaration", 1, module.Check{Kind: "declaration"})
	if err := e.Settle(ctx, runID); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"rotate": "verified", "rbac": "missed", "audit": "partial", "decl": "missed"}
	for id, state := range want {
		o, _ := st.Q.GetObjective(ctx, id)
		if o.State != state {
			t.Errorf("%s: state %s want %s", id, o.State, state)
		}
		if state != "verified" && !strings.Contains(o.Evidence, SlippedPrefix) {
			t.Errorf("%s: gaps not recorded: %s", id, o.Evidence)
		}
	}
	if o, _ := st.Q.GetObjective(ctx, "decl"); o.Progress != 0 {
		t.Error("declaration earned progress")
	}
}

func labelledPod(name, app string, running bool) *corev1.Pod {
	p := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "onboarding", Labels: map[string]string{"app": app}}}
	if running {
		p.Status.Phase = corev1.PodRunning
		p.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}
	} else {
		p.Status.Phase = corev1.PodPending
	}
	return p
}

// Real Deployment pods have generated names; the module's check names the workload.
func TestPodRunningFindsGeneratedPodNameByAppLabel(t *testing.T) {
	e, _, _ := newVerifier(t, labelledPod("hello-goose-7d9f-abcde", "hello-goose", false), labelledPod("hello-goose-7d9f-fghij", "hello-goose", true))
	out := e.evaluate(context.Background(), module.Check{Kind: "podRunning", Params: map[string]string{"namespace": "onboarding", "name": "hello-goose"}})
	if !out.Verified {
		t.Fatalf("a Running+Ready pod of the workload should pass: %+v", out)
	}
}

func TestPodRunningFailsWhileOnlyCrashLoopingPodsExist(t *testing.T) {
	e, _, _ := newVerifier(t, labelledPod("hello-goose-7d9f-abcde", "hello-goose", false))
	out := e.evaluate(context.Background(), module.Check{Kind: "podRunning", Params: map[string]string{"namespace": "onboarding", "name": "hello-goose"}})
	if out.Verified {
		t.Fatalf("a pending pod must not pass: %+v", out)
	}
}

// runningFor is a Running+Ready pod whose container has been up for d (after
// restarts restarts) — what a crash-looping pod looks like between crashes
// when d is tiny.
func runningFor(name, app string, d time.Duration, restarts int32) *corev1.Pod {
	p := labelledPod(name, app, true)
	p.Status.ContainerStatuses = []corev1.ContainerStatus{{
		Name: app, Ready: true, RestartCount: restarts,
		State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(time.Now().Add(-d))}},
	}}
	return p
}

func TestPodRunningRejectsAPodThatJustRestarted(t *testing.T) {
	e, _, _ := newVerifier(t, runningFor("hello-goose-aaa", "hello-goose", time.Second, 4))
	out := e.evaluate(context.Background(), module.Check{Kind: "podRunning", Params: map[string]string{"namespace": "onboarding", "name": "hello-goose"}})
	if out.Verified {
		t.Fatalf("a pod that has been up for 1s after 4 restarts is crash-looping, not healthy: %+v", out)
	}
}

func TestPodRunningAcceptsAStablePod(t *testing.T) {
	e, _, _ := newVerifier(t, runningFor("hello-goose-aaa", "hello-goose", 40*time.Second, 4))
	out := e.evaluate(context.Background(), module.Check{Kind: "podRunning", Params: map[string]string{"namespace": "onboarding", "name": "hello-goose"}})
	if !out.Verified {
		t.Fatalf("a pod up for 40s is stable: %+v", out)
	}
}

func TestDeploymentHealthyRejectsCrashLoopingPodsDespiteReadyStatus(t *testing.T) {
	one := int32(1)
	d := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "hello-goose", Namespace: "onboarding"},
		Spec:       appsv1.DeploymentSpec{Replicas: &one, Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "hello-goose"}}},
		Status:     appsv1.DeploymentStatus{ReadyReplicas: 1, Replicas: 1},
	}
	e, _, _ := newVerifier(t, d, runningFor("hello-goose-aaa", "hello-goose", time.Second, 7))
	out := e.evaluate(context.Background(), module.Check{Kind: "deploymentHealthy", Params: map[string]string{"namespace": "onboarding", "name": "hello-goose"}})
	if out.Verified {
		t.Fatalf("ready status between crashes must not count as healthy: %+v", out)
	}
}

func TestDeploymentHealthyAcceptsStablePods(t *testing.T) {
	one := int32(1)
	d := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "hello-goose", Namespace: "onboarding"},
		Spec:       appsv1.DeploymentSpec{Replicas: &one, Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "hello-goose"}}},
		Status:     appsv1.DeploymentStatus{ReadyReplicas: 1, Replicas: 1},
	}
	e, _, _ := newVerifier(t, d, runningFor("hello-goose-aaa", "hello-goose", time.Minute, 0))
	out := e.evaluate(context.Background(), module.Check{Kind: "deploymentHealthy", Params: map[string]string{"namespace": "onboarding", "name": "hello-goose"}})
	if !out.Verified {
		t.Fatalf("stable pods must verify: %+v", out)
	}
}

// The "Scale Checkout to Zero" incident is the outage: zero replicas must not
// read as healthy, or the chaos itself would solve the objective.
func TestDeploymentScaledToZeroIsNotHealthy(t *testing.T) {
	zero := int32(0)
	d := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "checkout", Namespace: "honkart"},
		Spec:       appsv1.DeploymentSpec{Replicas: &zero},
	}
	e, _, _ := newVerifier(t, d)
	out := e.evaluate(context.Background(), module.Check{Kind: "deploymentHealthy", Params: map[string]string{"namespace": "honkart", "name": "checkout"}})
	if out.Verified {
		t.Fatalf("a deployment scaled to zero is down, not healthy: %+v", out)
	}
	if len(out.Gaps) == 0 {
		t.Fatal("the gap should say nothing is serving")
	}
}

func limitedDeploy(mem string) *appsv1.Deployment {
	q := resource.MustParse(mem)
	cpu := resource.MustParse("250m")
	one := int32(1)
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "telemetry-ingest", Namespace: "featherworks"},
		Spec: appsv1.DeploymentSpec{Replicas: &one, Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{{
			Name: "c", Resources: corev1.ResourceRequirements{Limits: corev1.ResourceList{corev1.ResourceMemory: q, corev1.ResourceCPU: cpu}},
		}}}}},
	}
}

func limitsCheck(min, max string) module.Check {
	p := map[string]string{"namespace": "featherworks", "name": "telemetry-ingest"}
	if min != "" {
		p["minMemory"] = min
	}
	if max != "" {
		p["maxMemory"] = max
	}
	return module.Check{Kind: "resourceLimitsSet", Params: p}
}

func TestResourceLimitsBelowTheRequiredMinimumDoNotVerify(t *testing.T) {
	e, _, _ := newVerifier(t, limitedDeploy("64Mi"))
	out := e.evaluate(context.Background(), limitsCheck("384Mi", "1Gi"))
	if out.Verified || len(out.Gaps) == 0 || !strings.Contains(out.Gaps[0], "too low") {
		t.Fatalf("64Mi under a 384Mi floor must not verify, with a 'too low' gap: %+v", out)
	}
}

func TestOverProvisionedLimitsDoNotVerify(t *testing.T) {
	e, _, _ := newVerifier(t, limitedDeploy("4Gi"))
	out := e.evaluate(context.Background(), limitsCheck("384Mi", "1Gi"))
	if out.Verified || len(out.Gaps) == 0 || !strings.Contains(out.Gaps[0], "over-provisioned") {
		t.Fatalf("4Gi over a 1Gi ceiling must not verify: %+v", out)
	}
}

func TestLimitsInsideTheWindowVerify(t *testing.T) {
	e, _, _ := newVerifier(t, limitedDeploy("512Mi"))
	if out := e.evaluate(context.Background(), limitsCheck("384Mi", "1Gi")); !out.Verified {
		t.Fatalf("512Mi is inside [384Mi,1Gi]: %+v", out)
	}
	// Without bounds the old behaviour holds: any limits count.
	if out := e.evaluate(context.Background(), limitsCheck("", "")); !out.Verified {
		t.Fatalf("unbounded check should accept set limits: %+v", out)
	}
}

func stagedSecret(staged map[string]string, current map[string][]byte, annotations map[string]string) *corev1.Secret {
	if annotations == nil {
		annotations = map[string]string{}
	}
	annotations[cluster.OriginalHashAnnotation] = cluster.FingerprintStrings(staged)
	annotations[cluster.OriginalKeyHashesAnnotation] = cluster.KeyHashesStrings(staged)
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "records-db", Namespace: ns, Annotations: annotations},
		Data:       current,
	}
}

func rotationCheck() module.Check {
	return module.Check{Kind: "secretRotated", Params: map[string]string{"namespace": ns, "name": "records-db"}}
}

// A real player rotates by changing the data (patch/replace); no annotation needed.
func TestSecretRotatedWhenItsDataChangedFromTheStagedValue(t *testing.T) {
	staged := map[string]string{"DB_PASSWORD": "honkart-was-here-2am"}
	s := stagedSecret(staged, map[string][]byte{"DB_PASSWORD": []byte("n3w-Str0ng-Value-xyz")}, map[string]string{"goose.dev/leaked": "true"})
	e, _, _ := newVerifier(t, s)
	if out := e.evaluate(context.Background(), rotationCheck()); !out.Verified {
		t.Fatalf("changed data must count as rotated even while the leak annotation lingers: %+v", out)
	}
}

func TestSecretNotRotatedWhileDataIsStillTheStagedValue(t *testing.T) {
	staged := map[string]string{"DB_PASSWORD": "honkart-was-here-2am"}
	s := stagedSecret(staged, map[string][]byte{"DB_PASSWORD": []byte("honkart-was-here-2am")}, map[string]string{"goose.dev/leaked": "true"})
	e, _, _ := newVerifier(t, s)
	out := e.evaluate(context.Background(), rotationCheck())
	if out.Verified || len(out.Gaps) == 0 || !strings.Contains(out.Gaps[0], "leaked") {
		t.Fatalf("unchanged leaked data is not rotated: %+v", out)
	}
}

func rolloutDeploy(gen, observed int64, desired, ready, updated, total int32) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "telemetry-ingest", Namespace: "featherworks", Generation: gen},
		Spec:       appsv1.DeploymentSpec{Replicas: &desired, Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "telemetry-ingest"}}},
		Status:     appsv1.DeploymentStatus{ObservedGeneration: observed, ReadyReplicas: ready, UpdatedReplicas: updated, Replicas: total},
	}
}

func ingestCheck() module.Check {
	return module.Check{Kind: "deploymentHealthy", Params: map[string]string{"namespace": "featherworks", "name": "telemetry-ingest"}}
}

// A stuck rolling update keeps the old pod serving while the new (sabotaged)
// pod never becomes ready. Old-and-ready must not read as healthy.
func TestStuckRolloutIsNotHealthy(t *testing.T) {
	old := runningFor("ti-old", "telemetry-ingest", time.Hour, 0)
	old.Namespace = "featherworks"
	// desired 1, 1 ready (the OLD pod), but 0 pods are on the new template and a surge pod exists.
	e, _, _ := newVerifier(t, rolloutDeploy(2, 2, 1, 1, 0, 2), old)
	out := e.evaluate(context.Background(), ingestCheck())
	if out.Verified {
		t.Fatalf("a rollout that has not completed must not verify: %+v", out)
	}
}

func TestCompletedRolloutIsHealthy(t *testing.T) {
	p := runningFor("ti-new", "telemetry-ingest", time.Hour, 0)
	p.Namespace = "featherworks"
	e, _, _ := newVerifier(t, rolloutDeploy(2, 2, 1, 1, 1, 1), p)
	if out := e.evaluate(context.Background(), ingestCheck()); !out.Verified {
		t.Fatalf("complete rollout with a stable ready pod must verify: %+v", out)
	}
}

func TestSpecChangeNotYetObservedIsNotHealthy(t *testing.T) {
	p := runningFor("ti-old", "telemetry-ingest", time.Hour, 0)
	p.Namespace = "featherworks"
	e, _, _ := newVerifier(t, rolloutDeploy(3, 2, 1, 1, 1, 1), p)
	if out := e.evaluate(context.Background(), ingestCheck()); out.Verified {
		t.Fatalf("generation 3 not yet observed (status is stale) must not verify: %+v", out)
	}
}

// A slow crasher (e.g. an OOM every ~25s) is "up" for longer than stableFor
// between crashes; a recent termination must still disqualify it.
func TestRecentTerminationIsNotStable(t *testing.T) {
	p := runningFor("hello-goose-aaa", "hello-goose", 40*time.Second, 3)
	p.Status.ContainerStatuses[0].LastTerminationState = corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
		Reason: "OOMKilled", FinishedAt: metav1.NewTime(time.Now().Add(-41 * time.Second)),
	}}
	e, _, _ := newVerifier(t, p)
	out := e.evaluate(context.Background(), module.Check{Kind: "podRunning", Params: map[string]string{"namespace": "onboarding", "name": "hello-goose"}})
	if out.Verified {
		t.Fatalf("a pod killed 41s ago is still crash-looping: %+v", out)
	}
}

// "Restore" and "survive" objectives are meaningless until something has gone
// wrong: a healthy workload at staging time must not pre-verify them.
func TestObservedFailureGateHoldsAHealthyWorkloadBack(t *testing.T) {
	healthy := runningFor("ti-ok", "telemetry-ingest", time.Hour, 0)
	healthy.Namespace = "featherworks"
	e, st, runID := newVerifier(t, rolloutDeploy(1, 1, 1, 1, 1, 1), healthy)
	ctx := context.Background()
	chk := module.Check{Kind: "deploymentHealthy", Params: map[string]string{"namespace": "featherworks", "name": "telemetry-ingest", "requireObservedFailure": "true"}}
	addObjective(t, st, runID, "restore", "monitoring", 1, chk)

	if _, err := e.VerifyRun(ctx, runID, nil); err != nil {
		t.Fatal(err)
	}
	if o, _ := st.Q.GetObjective(ctx, "restore"); o.State == "verified" {
		t.Fatal("a never-broken workload must not verify a restore objective")
	}

	// It breaks (scaled to zero) ...
	var d appsv1.Deployment
	_ = e.client.Get(ctx, client.ObjectKey{Namespace: "featherworks", Name: "telemetry-ingest"}, &d)
	zero := int32(0)
	d.Spec.Replicas = &zero
	d.Status.ReadyReplicas, d.Status.UpdatedReplicas, d.Status.Replicas = 0, 0, 0
	if err := e.client.Update(ctx, &d); err != nil {
		t.Fatal(err)
	}
	_, _ = e.VerifyRun(ctx, runID, nil)
	// ... and is then fixed.
	one := int32(1)
	d.Spec.Replicas = &one
	d.Status.ReadyReplicas, d.Status.UpdatedReplicas, d.Status.Replicas = 1, 1, 1
	if err := e.client.Update(ctx, &d); err != nil {
		t.Fatal(err)
	}
	_, _ = e.VerifyRun(ctx, runID, nil)
	if o, _ := st.Q.GetObjective(ctx, "restore"); o.State != "verified" {
		t.Fatalf("after a failure was observed and fixed it must verify, state=%s", o.State)
	}
}

// A leaked secret with several credentials is rotated only when none of them is
// still the leaked value.
func TestSecretWithOneCredentialStillLeakedIsNotRotated(t *testing.T) {
	staged := map[string]string{"API_TOKEN": "tok-leaked", "DB_PASSWORD": "honkart-was-here-2am"}
	s := stagedSecret(staged, map[string][]byte{"API_TOKEN": []byte("tok-leaked"), "DB_PASSWORD": []byte("n3w-Str0ng-Value-xyz")}, map[string]string{"goose.dev/leaked": "true"})
	e, _, _ := newVerifier(t, s)
	out := e.evaluate(context.Background(), rotationCheck())
	if out.Verified || len(out.Gaps) == 0 || !strings.Contains(out.Gaps[0], "API_TOKEN") {
		t.Fatalf("a credential still holding its leaked value must block rotation, naming the key: %+v", out)
	}
}

// A username is not a credential: rotating just the password is a rotation.
func TestRotatingOnlyThePasswordIsEnough(t *testing.T) {
	staged := map[string]string{"DB_USER": "records", "DB_PASSWORD": "honkart-was-here-2am"}
	s := stagedSecret(staged, map[string][]byte{"DB_USER": []byte("records"), "DB_PASSWORD": []byte("n3w-Str0ng-Value-xyz")}, map[string]string{"goose.dev/leaked": "true"})
	e, _, _ := newVerifier(t, s)
	if out := e.evaluate(context.Background(), rotationCheck()); !out.Verified {
		t.Fatalf("the unchanged username must not block a rotated password: %+v", out)
	}
}

// Deleting the Secret and creating a fresh one is a legitimate rotation: the
// recreated object carries none of the staging annotations.
func TestRecreatedSecretCountsAsRotated(t *testing.T) {
	s := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "records-db", Namespace: ns},
		Data:       map[string][]byte{"DB_PASSWORD": []byte("n3w-Str0ng-Value-xyz")},
	}
	e, _, _ := newVerifier(t, s)
	if out := e.evaluate(context.Background(), rotationCheck()); !out.Verified {
		t.Fatalf("a delete-and-recreate rotation must be credited: %+v", out)
	}
}

func TestRecreatedEmptySecretIsNotRotated(t *testing.T) {
	s := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "records-db", Namespace: ns}}
	e, _, _ := newVerifier(t, s)
	if out := e.evaluate(context.Background(), rotationCheck()); out.Verified {
		t.Fatalf("an empty secret is not a rotation: %+v", out)
	}
}

func TestLimitsExactlyAtTheFloorVerify(t *testing.T) {
	e, _, _ := newVerifier(t, limitedDeploy("384Mi"))
	if out := e.evaluate(context.Background(), limitsCheck("384Mi", "1Gi")); !out.Verified {
		t.Fatalf("the floor itself is allowed: %+v", out)
	}
}

// The capstone's ledger is a StatefulSet and its objective is a
// deploymentHealthy check: the same check must read a StatefulSet by that name.
func ledgerSTS(ready, desired int32) *appsv1.StatefulSet {
	return &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{Name: "finance-ledger", Namespace: "gagglecorp-finance"},
		Spec:       appsv1.StatefulSetSpec{Replicas: &desired},
		Status:     appsv1.StatefulSetStatus{ReadyReplicas: ready, Replicas: desired},
	}
}

func ledgerCheck() module.Check {
	return module.Check{Kind: "deploymentHealthy", Params: map[string]string{"namespace": "gagglecorp-finance", "name": "finance-ledger"}}
}

func TestDeploymentHealthyAcceptsAReadyStatefulSet(t *testing.T) {
	e, _, _ := newVerifier(t, ledgerSTS(2, 2))
	if out := e.evaluate(context.Background(), ledgerCheck()); !out.Verified {
		t.Fatalf("a ready StatefulSet must verify: %+v", out)
	}
}

func TestDeploymentHealthyRejectsAStatefulSetThatIsNotReady(t *testing.T) {
	e, _, _ := newVerifier(t, ledgerSTS(1, 2))
	out := e.evaluate(context.Background(), ledgerCheck())
	if out.Verified || len(out.Gaps) == 0 || !strings.Contains(out.Gaps[0], "finance-ledger") {
		t.Fatalf("1/2 ready must be a named gap: %+v", out)
	}
}

func TestDeploymentHealthyStatefulSetScaledToZeroIsNotHealthy(t *testing.T) {
	e, _, _ := newVerifier(t, ledgerSTS(0, 0))
	if out := e.evaluate(context.Background(), ledgerCheck()); out.Verified {
		t.Fatalf("a StatefulSet scaled to zero is down, not healthy: %+v", out)
	}
}

func TestDeploymentHealthyWithNeitherKindIsAGap(t *testing.T) {
	e, _, _ := newVerifier(t)
	out := e.evaluate(context.Background(), ledgerCheck())
	if out.Verified || len(out.Gaps) == 0 {
		t.Fatalf("nothing staged must be a gap: %+v", out)
	}
}

func ledgerWithPod(restarts int32, up time.Duration) (*appsv1.StatefulSet, *corev1.Pod) {
	s := ledgerSTS(1, 1)
	s.Spec.Selector = &metav1.LabelSelector{MatchLabels: map[string]string{"app": "finance-ledger"}}
	p := runningFor("finance-ledger-0", "finance-ledger", up, restarts)
	p.Namespace = "gagglecorp-finance"
	return s, p
}

// Ready between crashes is not healthy, for a StatefulSet as for a Deployment.
func TestStatefulSetHealthyRejectsACrashLoopingPod(t *testing.T) {
	s, p := ledgerWithPod(7, time.Second)
	e, _, _ := newVerifier(t, s, p)
	if out := e.evaluate(context.Background(), ledgerCheck()); out.Verified {
		t.Fatalf("a ledger that keeps restarting must not verify: %+v", out)
	}
}

func TestStatefulSetHealthyAcceptsAStablePod(t *testing.T) {
	s, p := ledgerWithPod(2, time.Minute)
	e, _, _ := newVerifier(t, s, p)
	if out := e.evaluate(context.Background(), ledgerCheck()); !out.Verified {
		t.Fatalf("a stable ledger must verify: %+v", out)
	}
}

func TestStatefulSetHealthyWaitsForTheRolloutToFinish(t *testing.T) {
	s := ledgerSTS(1, 1)
	s.Status.CurrentRevision, s.Status.UpdateRevision = "ledger-1", "ledger-2"
	e, _, _ := newVerifier(t, s)
	out := e.evaluate(context.Background(), ledgerCheck())
	if out.Verified || len(out.Gaps) == 0 || !strings.Contains(out.Gaps[0], "rolled out") {
		t.Fatalf("a mid-rollout StatefulSet is a gap: %+v", out)
	}
}

// Only "no such Deployment" falls back to a StatefulSet: a failed read is a
// failed read, never a pass.
func TestDeploymentHealthyDoesNotFallBackOnAReadError(t *testing.T) {
	c := fake.NewClientBuilder().WithObjects(ledgerSTS(1, 1)).WithInterceptorFuncs(interceptor.Funcs{
		Get: func(ctx context.Context, cl client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if _, isDep := obj.(*appsv1.Deployment); isDep {
				return apierrors.NewForbidden(schema.GroupResource{Resource: "deployments"}, key.Name, errors.New("rbac"))
			}
			return cl.Get(ctx, key, obj, opts...)
		},
	}).Build()
	e, _, _ := newVerifier(t)
	e.client = c
	if out := e.evaluate(context.Background(), ledgerCheck()); out.Verified {
		t.Fatalf("a forbidden read must not verify: %+v", out)
	}
}
