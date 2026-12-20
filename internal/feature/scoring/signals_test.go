package scoring

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func verifiedAt(weight float64, after time.Duration) ObjectiveFact {
	return ObjectiveFact{Weight: weight, Progress: 100, Verified: true, VerifiedAt: t0.Add(after)}
}

func inRange(t *testing.T, name string, v float64) {
	t.Helper()
	if v < 0 || v > 100 {
		t.Fatalf("%s out of 0-100: %v", name, v)
	}
}

func TestSpeedScore(t *testing.T) {
	budget := 60 * time.Minute
	tests := []struct {
		name     string
		ev       RunEvidence
		min, max float64
	}{
		{"nothing", RunEvidence{Started: t0, Budget: budget}, 0, 0},
		{"instant", RunEvidence{Started: t0, Budget: budget, Objectives: []ObjectiveFact{verifiedAt(1, 0)}}, 100, 100},
		{"late still earns half", RunEvidence{Started: t0, Budget: budget, Objectives: []ObjectiveFact{verifiedAt(1, 2*budget)}}, 50, 50},
		{"unverified progress", RunEvidence{Started: t0, Budget: budget, Objectives: []ObjectiveFact{{Weight: 1, Progress: 50}}}, 19, 21},
		{"fast beats slow", RunEvidence{Started: t0, Budget: budget, Objectives: []ObjectiveFact{verifiedAt(1, 10*time.Minute)}}, 80, 100},
		{"uncontained incident drags", RunEvidence{Started: t0, Budget: budget,
			Objectives: []ObjectiveFact{verifiedAt(1, 0)}, Alerts: []AlertFact{{FiredAt: t0}}}, 69, 71},
	}
	for _, tc := range tests {
		got := SpeedScore(tc.ev)
		inRange(t, tc.name, got)
		if got < tc.min || got > tc.max {
			t.Errorf("%s: got %v want [%v,%v]", tc.name, got, tc.min, tc.max)
		}
	}
	fast := SpeedScore(RunEvidence{Started: t0, Budget: budget, Objectives: []ObjectiveFact{verifiedAt(1, 5*time.Minute)}})
	slow := SpeedScore(RunEvidence{Started: t0, Budget: budget, Objectives: []ObjectiveFact{verifiedAt(1, 50*time.Minute)}})
	if fast <= slow {
		t.Errorf("fast %v should beat slow %v", fast, slow)
	}
}

func TestCostScore(t *testing.T) {
	done := []ObjectiveFact{verifiedAt(1, 0)}
	tests := []struct {
		name string
		ev   RunEvidence
		want float64
	}{
		{"idle cluster earns nothing", RunEvidence{Resources: ResourceFact{Measured: true, Utilization: []float64{50}}}, 0},
		{"unmeasured neutral", RunEvidence{Objectives: done}, 70},
		{"right-sized", RunEvidence{Objectives: done, Resources: ResourceFact{Measured: true, Utilization: []float64{50, 60}}}, 100},
		{"over-provisioned", RunEvidence{Objectives: done, Resources: ResourceFact{Measured: true, Utilization: []float64{5}}}, 50},
		{"restarts waste", RunEvidence{Objectives: done, Resources: ResourceFact{Measured: true, Utilization: []float64{50}, Restarts: 5}}, 80},
		{"not ready waste", RunEvidence{Objectives: done, Resources: ResourceFact{Measured: true, Utilization: []float64{50}, Desired: 2, Ready: 1}}, 85},
	}
	for _, tc := range tests {
		if got := CostScore(tc.ev); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestStyleScore(t *testing.T) {
	ev := RunEvidence{Objectives: []ObjectiveFact{verifiedAt(1, 0)}}
	tests := []struct {
		name string
		ev   RunEvidence
		p    PlayerEvidence
		want float64
	}{
		{"no verified play", RunEvidence{}, PlayerEvidence{Ratings: []int{5}}, 0},
		{"neutral", ev, PlayerEvidence{}, 0.4*60 + 35 + 25},
		{"glowing review", ev, PlayerEvidence{Ratings: []int{5, 5}}, 100},
		{"hints cost independence", ev, PlayerEvidence{HintLevels: []int{1, 2}}, 0.4*60 + 0.35*70 + 25},
		{"interference flag", ev, PlayerEvidence{Flags: 1}, 0.4*60 + 35 + 0.25*65},
	}
	for _, tc := range tests {
		if got := StyleScore(tc.ev, tc.p); got < tc.want-0.001 || got > tc.want+0.001 {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestTeamworkScore(t *testing.T) {
	ev := RunEvidence{Objectives: []ObjectiveFact{verifiedAt(1, 0)}}
	local := PlayerEvidence{Mentoring: MentoringFact{Mentor: 1}}
	cross := PlayerEvidence{Mentoring: MentoringFact{Mentor: 1, CrossMentor: 1}}
	if l, c := TeamworkScore(ev, local), TeamworkScore(ev, cross); c-25 != (l-25)*2 {
		t.Errorf("cross-flock mentoring should count double: local %v cross %v", l, c)
	}
	if got := TeamworkScore(ev, PlayerEvidence{HonksAnswers: 1}); got != 45 {
		t.Errorf("honk answered: %v", got)
	}
	ignored := TeamworkScore(ev, PlayerEvidence{IgnoredHonks: true})
	if ignored != 10 {
		t.Errorf("ignored honks should lose 15: %v", ignored)
	}
	solo := RunEvidence{Solo: true, Objectives: ev.Objectives}
	if got := TeamworkScore(solo, PlayerEvidence{Messages: 10, HonksAnswers: 3}); got != 25 {
		t.Errorf("solo scores flock lift only: %v", got)
	}
	if got := TeamworkScore(ev, PlayerEvidence{Messages: 100, HonksAnswers: 10}); got != 100 {
		t.Errorf("clamped: %v", got)
	}
}

func TestLearningScore(t *testing.T) {
	tests := []struct {
		name string
		p    PlayerEvidence
		want float64
	}{
		{"nothing", PlayerEvidence{}, 0},
		{"badges cap", PlayerEvidence{RunBadges: 9}, 30},
		{"post only", PlayerEvidence{Post: QuizFact{Taken: true, Score: 100}}, 20},
		{"pre/post gain", PlayerEvidence{Pre: QuizFact{true, 0}, Post: QuizFact{true, 100}}, 30},
		{"debrief check", PlayerEvidence{Debrief: QuizFact{true, 100}}, 15},
		{"pre without post ignored", PlayerEvidence{Pre: QuizFact{true, 100}}, 0},
		{"retention", PlayerEvidence{Retained: 2}, 10},
		{"instructor feedback", PlayerEvidence{Ratings: []int{5}}, 20},
		{"everything clamps", PlayerEvidence{RunBadges: 5, Retained: 5, Ratings: []int{5},
			Pre: QuizFact{true, 0}, Post: QuizFact{true, 100}, Debrief: QuizFact{true, 100}}, 100},
	}
	for _, tc := range tests {
		got := LearningScore(tc.p)
		inRange(t, tc.name, got)
		if got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
