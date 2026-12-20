// Package events defines the game/story event types extensions can react to
// (FR-54) — the public surface mirroring the SSE event catalog. The operator's
// internal bus (internal/platform/events) carries these types.
package events

// The 30 typed events (api/components/schemas/events.yaml).
const (
	SessionPhase      = "session.phase"
	SessionEnded      = "session.ended"
	PlayerJoined      = "player.joined"
	PlayerLeft        = "player.left"
	PlayerRole        = "player.role"
	StoryBeat         = "story.beat"
	StoryNarrator     = "story.narrator"
	ChaosIncident     = "chaos.incident"
	ChaosTier         = "chaos.tier"
	GooseDefeated     = "goose.defeated"
	ObjectiveProgress = "objective.progress"
	ObjectiveVerified = "objective.verified"
	ScoreUpdate       = "score.update"
	ClusterVitals     = "cluster.vitals"
	ClusterStaging    = "cluster.staging"
	TableMessage      = "table.message"
	DeclarationNew    = "declaration.new"
	VoteUpdate        = "vote.update"
	HintAvailable     = "hint.available"
	DebriefReady      = "debrief.ready"
	RunPhase          = "run.phase"
	AvatarState       = "avatar.state"
	HonkCalled        = "honk.called"
	HonkAnswered      = "honk.answered"
	AbilityActivated  = "ability.activated"
	TrailUnmasked     = "trail.unmasked"
	CampaignChapter   = "campaign.chapter"
	CliffhangerSaved  = "cliffhanger.saved"
	FlagRaised        = "flag.raised"
	PlayerMuted       = "player.muted"
)

// Visibility levels (FR-69).
const (
	VisibilityPublic = "public"
	VisibilityRole   = "role"
	VisibilityPlayer = "player"
)

// Internal actors for the replay trail.
const (
	ActorGoose  = "goose"
	ActorSystem = "system"
)
