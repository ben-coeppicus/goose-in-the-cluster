package chaos

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
)

const restartedAt = "kubectl.kubernetes.io/restartedAt"

func effectEngine(objs ...client.Object) (*Engine, client.Client) {
	c := fake.NewClientBuilder().WithObjects(objs...).Build()
	return &Engine{client: c}, c
}

func incident(kind, ns, name string) pkgchaos.Incident {
	return pkgchaos.Incident{Effect: pkgchaos.Effect{Kind: kind, Params: map[string]string{"namespace": ns, "name": name}}}
}

func podFor(app, name string, ready bool) *corev1.Pod {
	st := corev1.ConditionFalse
	if ready {
		st = corev1.ConditionTrue
	}
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "honkart", Labels: map[string]string{"app": app}},
		Status:     corev1.PodStatus{Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: st}}},
	}
}

func deployUsing(name string, envFrom []corev1.EnvFromSource, vols []corev1.Volume) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "featherworks"},
		Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: name, EnvFrom: envFrom}},
			Volumes:    vols,
		}}},
	}
}

func TestDeletePodResolvesByAppLabel(t *testing.T) {
	e, c := effectEngine(podFor("checkout", "checkout-abc", true), podFor("storefront", "storefront-xyz", true))
	if _, err := e.applyEffect(context.Background(), incident("deletePod", "honkart", "checkout")); err != nil {
		t.Fatal(err)
	}
	var p corev1.Pod
	if err := c.Get(context.Background(), types.NamespacedName{Namespace: "honkart", Name: "checkout-abc"}, &p); err == nil {
		t.Fatal("checkout-abc should be deleted")
	}
	if err := c.Get(context.Background(), types.NamespacedName{Namespace: "honkart", Name: "storefront-xyz"}, &p); err != nil {
		t.Fatalf("storefront pod must survive: %v", err)
	}
}

func TestDeletePodWithNothingToDeleteIsNotAnError(t *testing.T) {
	e, _ := effectEngine()
	if _, err := e.applyEffect(context.Background(), incident("deletePod", "honkart", "checkout")); err != nil {
		t.Fatalf("got %v, want nil", err)
	}
}

func TestBadConfigRestartsOnlyDependentDeployments(t *testing.T) {
	cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "telemetry-ingest", Namespace: "featherworks"}}
	viaEnv := deployUsing("ingest", []corev1.EnvFromSource{{ConfigMapRef: &corev1.ConfigMapEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "telemetry-ingest"}}}}, nil)
	viaVol := deployUsing("viewer", nil, []corev1.Volume{{Name: "c", VolumeSource: corev1.VolumeSource{ConfigMap: &corev1.ConfigMapVolumeSource{LocalObjectReference: corev1.LocalObjectReference{Name: "telemetry-ingest"}}}}})
	other := deployUsing("other", nil, nil)
	e, c := effectEngine(cm, viaEnv, viaVol, other)

	if _, err := e.applyEffect(context.Background(), incident("badConfig", "featherworks", "telemetry-ingest")); err != nil {
		t.Fatal(err)
	}
	var got corev1.ConfigMap
	_ = c.Get(context.Background(), client.ObjectKeyFromObject(cm), &got)
	if got.Data["GOOSE_SABOTAGE"] != "true" {
		t.Fatalf("ConfigMap not sabotaged: %v", got.Data)
	}
	restarted := func(name string) bool {
		var d appsv1.Deployment
		if err := c.Get(context.Background(), types.NamespacedName{Namespace: "featherworks", Name: name}, &d); err != nil {
			t.Fatal(err)
		}
		return d.Spec.Template.Annotations[restartedAt] != ""
	}
	if !restarted("ingest") || !restarted("viewer") {
		t.Fatal("dependents (envFrom and volume) must be restarted")
	}
	if restarted("other") {
		t.Fatal("unrelated deployment must not be restarted")
	}
}

func TestBadConfigMissingConfigMapIsReportedNotRestarted(t *testing.T) {
	d := deployUsing("ingest", nil, nil)
	e, c := effectEngine(d)
	if _, err := e.applyEffect(context.Background(), incident("badConfig", "featherworks", "telemetry-ingest")); err == nil {
		t.Fatal("expected an error for a missing ConfigMap")
	}
	var got appsv1.Deployment
	_ = c.Get(context.Background(), client.ObjectKeyFromObject(d), &got)
	if got.Spec.Template.Annotations[restartedAt] != "" {
		t.Fatal("nothing should restart when the ConfigMap is missing")
	}
}

// The Deployment controller writes status constantly, so a full Update from a
// listed copy can conflict. The incident must still land (patches don't).
func TestBadConfigSurvivesUpdateConflicts(t *testing.T) {
	cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "telemetry-ingest", Namespace: "featherworks"}}
	dep := deployUsing("ingest", []corev1.EnvFromSource{{ConfigMapRef: &corev1.ConfigMapEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "telemetry-ingest"}}}}, nil)
	c := fake.NewClientBuilder().WithObjects(cm, dep).WithInterceptorFuncs(interceptor.Funcs{
		Update: func(ctx context.Context, cl client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
			if _, isDep := obj.(*appsv1.Deployment); isDep {
				return apierrors.NewConflict(schema.GroupResource{Group: "apps", Resource: "deployments"}, obj.GetName(), nil)
			}
			return cl.Update(ctx, obj, opts...)
		},
	}).Build()
	e := &Engine{client: c}
	if _, err := e.applyEffect(context.Background(), incident("badConfig", "featherworks", "telemetry-ingest")); err != nil {
		t.Fatalf("incident must not fail on a Deployment update conflict: %v", err)
	}
	var got appsv1.Deployment
	_ = c.Get(context.Background(), client.ObjectKeyFromObject(dep), &got)
	if got.Spec.Template.Annotations[restartedAt] == "" {
		t.Fatal("dependent was not restarted")
	}
}
