package tui

import "fmt"

// StepKind is what the player can choose to do next.
type StepKind int

// The next-step choices offered on the summary screen.
const (
	StepContinue StepKind = iota + 1
	StepCreate
	StepBYO
	StepJoin
	StepQuit
)

// Step is one choice on the "where to next" list.
type Step struct {
	Kind      StepKind
	Label     string
	SessionID string
}

// nextSteps lists what the player can do given what discovery found: live
// sessions to continue (hosted ones first), then the ways to get a session.
func nextSteps(s Snapshot) []Step {
	var host, player []Step
	for _, x := range s.Sessions {
		if x.Ended {
			continue
		}
		name := x.Name
		if name == "" {
			name = x.ID
		}
		if x.Host {
			host = append(host, Step{StepContinue, fmt.Sprintf("Continue %q (host)", name), x.ID})
		} else {
			player = append(player, Step{StepContinue, fmt.Sprintf("Continue %q (player)", name), x.ID})
		}
	}
	out := append(host, player...)
	return append(out,
		Step{Kind: StepCreate, Label: "Create a new cluster (Hetzner)"},
		Step{Kind: StepBYO, Label: "Use my own cluster"},
		Step{Kind: StepJoin, Label: "Join a session"},
		Step{Kind: StepQuit, Label: "Quit"},
	)
}
