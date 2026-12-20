package runs

import "math"

// Endgame mechanisms a module may combine (FR-27).
const (
	MechVote   = "vote"
	MechRace   = "race"
	MechReveal = "reveal"
)

// Endgame scoring policy: deltas on one player's 0–100 dimensions.
const (
	flockWinTeamwork     = 6.0  // each non-saboteur when the flock names the saboteur
	rightAccusation      = 4.0  // learning for a voter who named the saboteur
	wrongAccusation      = 2.0  // learning lost by a voter who named an innocent
	saboteurWinStyle     = 10.0 // the saboteur outwitted the flock
	raceSpeedPerObj      = 6.0  // saboteur speed per completed secret objective
	revealMin, revealMax = -10.0, 15.0
)

// Inputs are the facts an endgame resolves from.
type Inputs struct {
	Saboteur   string
	Eligible   int            // seated players
	Votes      map[string]int // accused player -> votes
	Mechanisms []string       // enabled mechanisms
	// Secret objectives: how many the saboteur has and how many are complete.
	SecretTotal, SecretDone int
	// Reveal evidence: damage caused, evidence gathered, suspicion raised, 0–100.
	Damage, Evidence, Suspicion float64
}

// Outcome is the resolved endgame.
type Outcome struct {
	Winner      string // "flock" or "saboteur"
	Accused     string // plurality accusation, "" when inconclusive
	Caught      bool
	RaceWon     bool
	RevealScore float64
	Mechanisms  []string
}

func has(list []string, m string) bool {
	for _, v := range list {
		if v == m {
			return true
		}
	}
	return false
}

// normalizeMechanisms defaults an empty list to all three.
func normalizeMechanisms(in []string) []string {
	if len(in) == 0 {
		return []string{MechVote, MechRace, MechReveal}
	}
	return in
}

// accusation is the table's plurality accusation. It needs at least half the
// table behind one goose and no tie for the lead; otherwise it is inconclusive.
func accusation(votes map[string]int, eligible int) string {
	top, topID, tied := 0, "", false
	for id, n := range votes {
		switch {
		case n > top:
			top, topID, tied = n, id, false
		case n == top:
			tied = true
		}
	}
	if tied || top == 0 || top*2 < eligible {
		return ""
	}
	return topID
}

// revealScore weighs damage caused against evidence gathered and suspicion
// raised: a saboteur who did much damage while leaving little evidence scores
// high, one who was read from the evidence scores negative.
func revealScore(damage, evidence, suspicion float64) float64 {
	score := damage*0.25 - evidence*0.15 - suspicion*0.1
	return math.Max(revealMin, math.Min(revealMax, score))
}

// Resolve mixes the module's endgame mechanisms into one outcome. The flock
// wins by naming the saboteur (vote); the saboteur wins by being misnamed,
// finishing the secret objectives uncaught (race), or by a positive reveal
// score when reveal is the only mechanism. The game never lies about what
// happened: every input is public evidence or monitored progress.
func Resolve(in Inputs) Outcome {
	mech := normalizeMechanisms(in.Mechanisms)
	out := Outcome{Mechanisms: mech}
	if has(mech, MechVote) {
		out.Accused = accusation(in.Votes, in.Eligible)
		out.Caught = out.Accused != "" && out.Accused == in.Saboteur
	}
	if has(mech, MechRace) {
		out.RaceWon = !out.Caught && in.SecretTotal > 0 && in.SecretDone == in.SecretTotal
	}
	if has(mech, MechReveal) {
		out.RevealScore = revealScore(in.Damage, in.Evidence, in.Suspicion)
	}
	switch {
	case out.Caught:
		out.Winner = "flock"
	case out.Accused != "" && out.Accused != in.Saboteur: // wrong accusation
		out.Winner = "saboteur"
	case out.RaceWon:
		out.Winner = "saboteur"
	case has(mech, MechVote) && !has(mech, MechRace) && !has(mech, MechReveal):
		out.Winner = "saboteur" // never identified
	case has(mech, MechReveal) && !has(mech, MechVote) && !has(mech, MechRace):
		out.Winner = map[bool]string{true: "saboteur", false: "flock"}[out.RevealScore > 0]
	default:
		out.Winner = "flock" // withstood the saboteur
	}
	return out
}
