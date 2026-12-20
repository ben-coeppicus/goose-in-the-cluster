package scoring

import (
	"math"
	"time"
)

// Component caps and curves are named so the 0–100 scale stays auditable
// (FR-30/70). Every score function is pure and returns a value in [0,100].

// verifiedFraction is the weighted share of objectives monitoring has verified
// (FR-31); it gates dimensions that must not score without real progress.
func verifiedFraction(objs []ObjectiveFact) float64 {
	total, ok := 0.0, 0.0
	for _, o := range objs {
		total += o.Weight
		if o.Verified {
			ok += o.Weight
		}
	}
	if total <= 0 {
		return 0
	}
	return ok / total
}

// SpeedScore rewards objectives met and incidents contained quickly (modes.md).
// A late verification still earns half credit — there is no hard fail (FR-34).
func SpeedScore(ev RunEvidence) float64 {
	total, got := 0.0, 0.0
	for _, o := range ev.Objectives {
		total += o.Weight
		switch {
		case o.Verified:
			got += o.Weight * (0.5 + 0.5*timeliness(o.VerifiedAt.Sub(ev.Started), ev.Budget))
		default:
			got += o.Weight * 0.4 * clamp(o.Progress) / 100
		}
	}
	if total <= 0 {
		return 0
	}
	objScore := got / total * 100
	if len(ev.Alerts) == 0 {
		return clamp(objScore)
	}
	contain := 0.0
	for _, a := range ev.Alerts {
		if a.ContainedAt.IsZero() {
			continue
		}
		contain += 0.5 + 0.5*timeliness(a.ContainedAt.Sub(a.FiredAt), ev.Budget/4)
	}
	contain = contain / float64(len(ev.Alerts)) * 100
	return clamp(0.7*objScore + 0.3*contain)
}

// timeliness maps elapsed time to 1 (instant) .. 0 (at or past the budget).
func timeliness(elapsed, budget time.Duration) float64 {
	if budget <= 0 || elapsed <= 0 {
		return 1
	}
	return clamp01(1 - float64(elapsed)/float64(budget))
}

// CostScore rewards right-sizing: node utilisation inside a healthy band, few
// restarts, and no replicas wanted-but-not-ready. It is gated by verified play
// so an idle cluster is not "efficient" (FR-31). No vitals scores a neutral 70.
func CostScore(ev RunEvidence) float64 {
	gate := verifiedFraction(ev.Objectives)
	r := ev.Resources
	if !r.Measured {
		return clamp(70 * gate)
	}
	util := 100.0
	if len(r.Utilization) > 0 {
		sum := 0.0
		for _, u := range r.Utilization {
			sum += bandScore(u, 30, 75)
		}
		util = sum / float64(len(r.Utilization))
	}
	waste := float64(r.Restarts) * 4
	if r.Desired > 0 && r.Ready < r.Desired {
		waste += float64(r.Desired-r.Ready) / float64(r.Desired) * 30
	}
	return clamp((util - waste) * gate)
}

// bandScore is 100 inside [lo,hi] and falls off linearly outside it.
func bandScore(v, lo, hi float64) float64 {
	switch {
	case v < lo:
		return clamp(100 - (lo-v)*2)
	case v > hi:
		return clamp(100 - (v-hi)*3)
	}
	return 100
}

// StyleScore blends instructor approval, hint independence and clean conduct,
// gated by verified play. With no ratings the approval term is a neutral 60.
func StyleScore(ev RunEvidence, p PlayerEvidence) float64 {
	approval := 60.0
	if n := len(p.Ratings); n > 0 {
		sum := 0
		for _, r := range p.Ratings {
			sum += r
		}
		approval = clamp((float64(sum)/float64(n) - 1) / 4 * 100)
	}
	hintCost := 0.0
	for _, l := range p.HintLevels {
		hintCost += 10 * float64(maxInt(l, 1))
	}
	independence := clamp(100 - hintCost)
	clean := clamp(100 - 35*float64(p.Flags))
	return clamp((0.4*approval + 0.35*independence + 0.25*clean) * verifiedFraction(ev.Objectives))
}

// TeamworkScore rewards mentoring (cross-flock counts double), answering honks,
// table coordination and lifting the flock; a flock that ignores honks loses
// points (modes.md). Solo runs score on flock lift alone.
func TeamworkScore(ev RunEvidence, p PlayerEvidence) float64 {
	m := p.Mentoring
	pts := 15*float64(m.Mentor+m.CrossMentor) + 8*float64(m.Learner+m.CrossLearner) +
		10*float64(m.Handoffs+m.CrossHand) + 20*float64(p.HonksAnswers) +
		math.Min(20, 2*float64(p.Messages))
	if ev.Solo {
		pts = 0
	}
	pts += 25 * verifiedFraction(ev.Objectives)
	if p.IgnoredHonks {
		pts -= 15
	}
	return clamp(pts)
}

// LearningScore combines the FR-51 evidence streams: badges from verified play
// (30), pre/post and debrief comprehension (35), retention & replay (15) and
// instructor feedback (20, earned from ratings).
func LearningScore(p PlayerEvidence) float64 {
	badges := math.Min(30, 10*float64(p.RunBadges))
	quiz := 0.0
	if p.Post.Taken {
		quiz += p.Post.Score * 0.2
		if p.Pre.Taken {
			quiz += clamp(p.Post.Score-p.Pre.Score) * 0.1
		}
	}
	if p.Debrief.Taken {
		quiz += p.Debrief.Score * 0.15
	}
	retention := math.Min(15, 5*float64(p.Retained))
	feedback := 0.0
	if n := len(p.Ratings); n > 0 {
		sum := 0
		for _, r := range p.Ratings {
			sum += r
		}
		feedback = (float64(sum)/float64(n) - 1) / 4 * 20
	}
	return clamp(badges + math.Min(35, quiz) + retention + feedback)
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
