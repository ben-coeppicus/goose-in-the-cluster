package abilities

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// fakeChaos records interventions.
type fakeChaos struct {
	frozen    time.Duration
	contained []string
}

func (f *fakeChaos) Freeze(_ context.Context, _ string, d time.Duration) error {
	f.frozen = d
	return nil
}
func (f *fakeChaos) ContainAlert(_ context.Context, id string) error {
	f.contained = append(f.contained, id)
	return nil
}

type table struct {
	svc    *Service
	st     *store.Store
	ctx    context.Context
	chaos  *fakeChaos
	run    storegen.Run
	flock  storegen.Flock
	player storegen.Player
	other  storegen.Player
}

// newTable seats two geese in a live run with the real official roles loaded.
func newTable(t *testing.T, role string, opts ...Option) *table {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	ctx := context.Background()
	cs := content.New(st)
	if err := cs.LoadOfficial(ctx, contentfs.Official); err != nil {
		t.Fatal(err)
	}
	tb := &table{st: st, ctx: ctx, chaos: &fakeChaos{}}
	tb.flock = testutil.SeedFlock(t, st, "f", "ns-a")
	tb.player = testutil.SeedPlayer(t, st, "ann", role, tb.flock.ID)
	tb.other = testutil.SeedPlayer(t, st, "bo", "developer", tb.flock.ID)
	tb.run = testutil.SeedRun(t, st, tb.flock.ID, "coop", "adventure", tb.player, tb.other)
	opts = append([]Option{WithChaos(tb.chaos)}, opts...)
	tb.svc = New(st, testutil.NewBus(st), cs, opts...)
	if err := GrantForRole(ctx, st, cs, tb.player.ID, role); err != nil {
		t.Fatalf("grant %s: %v", role, err)
	}
	return tb
}

func (tb *table) alert(t *testing.T, layer, severity, incident, target string) storegen.ChaosAlert {
	t.Helper()
	al, err := tb.st.Q.CreateChaosAlert(tb.ctx, storegen.CreateChaosAlertParams{
		ID: ids.New(), RunID: tb.run.ID, IncidentID: incident, Layer: layer, Severity: severity,
		Title: incident, TargetRef: &target, Status: "active", FiredAt: "2026-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	return al
}

func (tb *table) objective(t *testing.T, id, title, check string, assignee *string) {
	t.Helper()
	if _, err := tb.st.Q.CreateObjective(tb.ctx, storegen.CreateObjectiveParams{
		ID: id, RunID: tb.run.ID, Title: title, Verb: "fix", Verification: "monitoring", State: "pending",
		Weight: 1, Scope: "flock", AssigneePlayerID: assignee, AssignedRoleIds: "[]", Concepts: "[]", CheckSpec: check,
	}); err != nil {
		t.Fatal(err)
	}
}

func (tb *table) uses(t *testing.T, ability string) *int64 {
	t.Helper()
	g, err := tb.st.Q.GetAbilityGrant(tb.ctx, storegen.GetAbilityGrantParams{PlayerID: tb.player.ID, AbilityID: ability})
	if err != nil {
		t.Fatal(err)
	}
	return g.UsesLeft
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != code {
		t.Fatalf("want code %q, got %v", code, err)
	}
}

func TestGrantForRoleReplacesPreviousRole(t *testing.T) {
	tb := newTable(t, "sre")
	if _, err := tb.st.Q.GetAbilityGrant(tb.ctx, storegen.GetAbilityGrantParams{PlayerID: tb.player.ID, AbilityID: "freeze-the-storm"}); err != nil {
		t.Fatal("sre should hold freeze-the-storm")
	}
	if err := GrantForRole(tb.ctx, tb.st, tb.svc.content, tb.player.ID, "security"); err != nil {
		t.Fatal(err)
	}
	grants, _ := tb.st.Q.ListAbilityGrants(tb.ctx, tb.player.ID)
	for _, g := range grants {
		if g.AbilityID == "freeze-the-storm" {
			t.Fatal("a role swap must withdraw the old role's abilities")
		}
	}
	if len(grants) == 0 {
		t.Fatal("the new role's abilities should be granted")
	}
}

func TestInterventionFreezeActsOnTheEngineAndSpendsOneUse(t *testing.T) {
	tb := newTable(t, "sre")
	res, err := tb.svc.Activate(tb.ctx, tb.player.ID, "freeze-the-storm")
	if err != nil {
		t.Fatal(err)
	}
	if res.Effect == nil || *res.Effect != "chaos-frozen" || tb.chaos.frozen != freezeStorm.duration {
		t.Fatalf("effect=%v frozen=%v", res.Effect, tb.chaos.frozen)
	}
	if u := tb.uses(t, "freeze-the-storm"); u == nil || *u != 0 {
		t.Fatalf("uses left = %v, want 0", u)
	}
	_, err = tb.svc.Activate(tb.ctx, tb.player.ID, "freeze-the-storm")
	wantCode(t, err, apperr.CodeAbilityExhausted)
	_, err = tb.svc.Activate(tb.ctx, tb.player.ID, "no-such")
	wantCode(t, err, "ability-not-found")
}

func TestInterventionContainPicksLoudestInDomainAndRefusesEmpty(t *testing.T) {
	tb := newTable(t, "security")
	_, err := tb.svc.Activate(tb.ctx, tb.player.ID, "revoke-access")
	wantCode(t, err, "conflict")
	if u := tb.uses(t, "revoke-access"); *u != 1 {
		t.Fatalf("a refused intervention must not spend the use, left=%d", *u)
	}
	tb.alert(t, "workload", "critical", "crashloop", "ns-a/Deployment/web")
	low := tb.alert(t, "security", "low", "leaked-note", "ns-a/Secret/a")
	high := tb.alert(t, "security", "high", "leaked-key", "ns-a/Secret/b")
	_ = low
	res, err := tb.svc.Activate(tb.ctx, tb.player.ID, "revoke-access")
	if err != nil {
		t.Fatal(err)
	}
	if len(tb.chaos.contained) != 1 || tb.chaos.contained[0] != high.ID || *res.Effect != "incident-contained:leaked-key" {
		t.Fatalf("contained=%v effect=%v", tb.chaos.contained, res.Effect)
	}
}

func TestInterventionForceTheVote(t *testing.T) {
	saboteur := ""
	tb := newTable(t, "lead", WithEndgame(func(context.Context, string) (string, error) { return saboteur, nil }))
	_, err := tb.svc.Activate(tb.ctx, tb.player.ID, "force-the-vote")
	wantCode(t, err, "conflict")
	if u := tb.uses(t, "force-the-vote"); *u != 1 {
		t.Fatal("no saboteur: the use must be kept")
	}
	saboteur = tb.other.ID
	res, err := tb.svc.Activate(tb.ctx, tb.player.ID, "force-the-vote")
	if err != nil || *res.Effect != "vote-forced" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestReportsReadTheClusterReadOnly(t *testing.T) {
	scheme := fake.NewClientBuilder().Build().Scheme()
	kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		&rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Name: "god", Namespace: "ns-a"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"*"}, Resources: []string{"*"}}}},
		&rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Name: "ok", Namespace: "ns-a"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"get"}, Resources: []string{"pods"}}}},
		&corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "ns-a"}, Spec: corev1.ServiceSpec{Selector: map[string]string{"app": "web"}}},
		&corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "ns-a"}, Spec: corev1.ServiceSpec{Selector: map[string]string{"app": "db"}}},
		&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "web-1", Namespace: "ns-a", Labels: map[string]string{"app": "web"}}},
		&appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "ns-a", Annotations: map[string]string{"deployment.kubernetes.io/revision": "3"}},
			Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "c", Image: "web:v3"}}}}}},
	).Build()

	sec := newTable(t, "security", WithClient(kube))
	res, err := sec.svc.Activate(sec.ctx, sec.player.ID, "rbac-audit")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(*res.Report.Body, "ns-a/god") || !strings.Contains(*res.Report.Body, "wildcard") {
		t.Errorf("rbac report should flag the wildcard role: %s", *res.Report.Body)
	}
	if over := (*res.Report.Data)["overPermissive"].([]string); len(over) != 1 || over[0] != "ns-a/god" {
		t.Errorf("overPermissive = %v", over)
	}

	net := newTable(t, "network", WithClient(kube))
	res, err = net.svc.Activate(net.ctx, net.player.ID, "traffic-map")
	if err != nil {
		t.Fatal(err)
	}
	if orphans := (*res.Report.Data)["selectorsWithNoPods"].([]string); len(orphans) != 1 || orphans[0] != "ns-a/db" {
		t.Errorf("selector with no pods should be flagged: %v", orphans)
	}

	rel := newTable(t, "release", WithClient(kube))
	res, err = rel.svc.Activate(rel.ctx, rel.player.ID, "pipeline-report")
	if err != nil || !strings.Contains(*res.Report.Body, "web:v3") || !strings.Contains(*res.Report.Body, "revision 3") {
		t.Errorf("pipeline report: %v %v", res.Report, err)
	}

	bare := newTable(t, "security") // no cluster client
	_, err = bare.svc.Activate(bare.ctx, bare.player.ID, "rbac-audit")
	wantCode(t, err, "conflict")
	if u := bare.uses(t, "rbac-audit"); *u != 3 {
		t.Fatal("an unreachable cluster must not cost a use")
	}
}

func TestReportsFromRunEvidence(t *testing.T) {
	tb := newTable(t, "observability")
	tb.alert(t, "workload", "high", "crashloop", "ns-a/Deployment/web")
	if _, err := tb.st.Q.CreateTrailEntry(tb.ctx, storegen.CreateTrailEntryParams{
		RunID: tb.run.ID, Seq: 1, Time: "2026-01-01T00:01:00Z", ActorPlayerID: &tb.other.ID,
		Action: "deleted ns-a/pods/p", Attribution: "visible",
	}); err != nil {
		t.Fatal(err)
	}
	res, err := tb.svc.Activate(tb.ctx, tb.player.ID, "clue-trail")
	if err != nil {
		t.Fatal(err)
	}
	body := *res.Report.Body
	if !strings.Contains(body, "crashloop") || !strings.Contains(body, "bo deleted ns-a/pods/p") {
		t.Errorf("clue trail should order incidents and attributed actions: %s", body)
	}
}

func TestShortcutsAreFilledWithTheLiveWorkload(t *testing.T) {
	tb := newTable(t, "developer")
	tb.alert(t, "workload", "high", "bad-rollout", "ns-a/Deployment/checkout")
	res, err := tb.svc.Activate(tb.ctx, tb.player.ID, "rollback-helper")
	if err != nil {
		t.Fatal(err)
	}
	cmds := strings.Join(*res.Helper.Commands, "\n")
	if !strings.Contains(cmds, "kubectl -n ns-a rollout undo deployment/checkout") {
		t.Errorf("rollback helper should target the broken deployment:\n%s", cmds)
	}
	// With no signal, the helper still works with placeholders.
	quiet := newTable(t, "intern")
	res, err = quiet.svc.Activate(quiet.ctx, quiet.player.ID, "starter-helper")
	if err != nil || !strings.Contains(strings.Join(*res.Helper.Commands, "\n"), "kubectl -n ns-a get pods") {
		t.Fatalf("starter helper: %+v %v", res.Helper, err)
	}
	if u := quiet.uses(t, "starter-helper"); u != nil {
		t.Fatalf("unlimited ability should stay unlimited, got %v", *u)
	}
}

func TestFavors(t *testing.T) {
	t.Run("delegate hands an open objective to the lightest-loaded goose", func(t *testing.T) {
		tb := newTable(t, "lead")
		tb.objective(t, "o1", "Fix the web", "{}", &tb.player.ID)
		res, err := tb.svc.Activate(tb.ctx, tb.player.ID, "delegate")
		if err != nil || res.Line == nil || !strings.Contains(res.Line.Text, "bo") {
			t.Fatalf("res=%+v err=%v", res, err)
		}
		o, _ := tb.st.Q.GetObjective(tb.ctx, "o1")
		if o.AssigneePlayerID == nil || *o.AssigneePlayerID != tb.other.ID {
			t.Fatalf("objective should move to bo: %+v", o.AssigneePlayerID)
		}
		_, err = tb.svc.Activate(tb.ctx, tb.player.ID, "delegate")
		wantCode(t, err, "conflict") // nothing left to delegate
	})
	t.Run("call-the-honk calls aid for the flock", func(t *testing.T) {
		var called string
		tb := newTable(t, "lead", WithHonk(func(_ context.Context, flock string, req api.HonkRequest) (api.Honk, error) {
			called = flock + ":" + *req.Message
			return api.Honk{}, nil
		}))
		if _, err := tb.svc.Activate(tb.ctx, tb.player.ID, "call-the-honk"); err != nil || !strings.HasPrefix(called, tb.flock.ID+":ann") {
			t.Fatalf("called=%q err=%v", called, err)
		}
	})
	t.Run("breach ruling reports facts only", func(t *testing.T) {
		tb := newTable(t, "security")
		res, _ := tb.svc.Activate(tb.ctx, tb.player.ID, "breach-ruling")
		if !strings.Contains(res.Line.Text, "Nothing on record") {
			t.Errorf("with no breach the ruling must say so: %s", res.Line.Text)
		}
		tb.alert(t, "security", "high", "leaked-key", "ns-a/Secret/k")
		res, _ = tb.svc.Activate(tb.ctx, tb.player.ID, "breach-ruling")
		if !strings.Contains(res.Line.Text, "leaked-key is a real breach (still live)") {
			t.Errorf("ruling = %s", res.Line.Text)
		}
	})
}

func TestMentorPingDeliversNextHintFree(t *testing.T) {
	tb := newTable(t, "intern")
	m, err := tb.svc.content.InternalModule(tb.ctx, "first-day-on-the-job")
	if err != nil {
		t.Skip("official module unavailable")
	}
	tb.run.ModuleSlug = m.Slug
	if _, err := tb.st.DB.ExecContext(tb.ctx, "UPDATE runs SET module_slug = ? WHERE id = ?", m.Slug, tb.run.ID); err != nil {
		t.Fatal(err)
	}
	var withHints string
	for _, o := range m.Objectives {
		if len(o.Hints) > 0 && !o.Secret {
			withHints = o.ID
			tb.objective(t, o.ID, o.Title, "{}", nil)
			break
		}
	}
	if withHints == "" {
		t.Skip("module has no authored hints")
	}
	if _, err := tb.svc.Activate(tb.ctx, tb.player.ID, "mentor-ping"); err != nil {
		t.Fatal(err)
	}
	hints, _ := tb.st.Q.ListHintsByPlayer(tb.ctx, storegen.ListHintsByPlayerParams{RunID: tb.run.ID, PlayerID: tb.player.ID})
	if len(hints) != 1 || hints[0].Level != 1 {
		t.Fatalf("hints = %+v", hints)
	}
	rp, _ := tb.st.Q.ListRunPlayers(tb.ctx, tb.run.ID)
	for _, p := range rp {
		if p.PlayerID == tb.player.ID && p.HintsUsed != 0 {
			t.Error("a mentor's hint must not count against the player's hints-used")
		}
	}
}
