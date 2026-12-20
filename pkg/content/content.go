// Package content is the public extension surface for content sources: the
// company/campaign/badge declarations, the Bundle that aggregates a source's
// content, and loading/validation (FR-45/46/99). Modules, chaos packs, roles,
// scoring variants and skins live in their own pkg packages.
package content

import (
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/role"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/skin"
)

// Bundle aggregates all content from one source.
type Bundle struct {
	Modules         []module.Module   `yaml:"-" json:"modules"`
	Companies       []Company         `yaml:"-" json:"companies"`
	Roles           []role.Role       `yaml:"-" json:"roles"`
	Badges          []Badge           `yaml:"-" json:"badges"`
	ChaosPacks      []chaos.Pack      `yaml:"-" json:"chaosPacks"`
	ScoringVariants []scoring.Variant `yaml:"-" json:"scoringVariants"`
	Skins           []skin.Skin       `yaml:"-" json:"skins"`
	Campaigns       []Campaign        `yaml:"-" json:"campaigns"`
}

// Company is an example company with its cast, applications and problems.
type Company struct {
	Slug            string        `yaml:"slug" json:"slug"`
	Name            string        `yaml:"name" json:"name"`
	Industry        string        `yaml:"industry" json:"industry"`
	Domain          string        `yaml:"domain" json:"domain"` // workloads|networking|security
	DifficultyOrder int           `yaml:"difficultyOrder" json:"difficultyOrder"`
	Tagline         string        `yaml:"tagline,omitempty" json:"tagline,omitempty"`
	Fiction         string        `yaml:"fiction" json:"fiction"`
	Cast            []CastMember  `yaml:"cast" json:"cast"`
	Applications    []Application `yaml:"applications" json:"applications"`
	ProblemCatalog  []Problem     `yaml:"problemCatalog" json:"problemCatalog"`
}

// CastMember is a goose in the company fiction.
type CastMember struct {
	ID          string `yaml:"id" json:"id"`
	Name        string `yaml:"name" json:"name"`
	Role        string `yaml:"role" json:"role"` // role in fiction, not a player RoleId
	Personality string `yaml:"personality,omitempty" json:"personality,omitempty"`
	Appearance  string `yaml:"appearance,omitempty" json:"appearance,omitempty"`
}

// Application is a realistic workload the company runs.
type Application struct {
	Slug         string `yaml:"slug" json:"slug"`
	Name         string `yaml:"name" json:"name"`
	Architecture string `yaml:"architecture" json:"architecture"`
	Description  string `yaml:"description,omitempty" json:"description,omitempty"`
	RepoPath     string `yaml:"repoPath,omitempty" json:"repoPath,omitempty"`
}

// Problem is an entry in the company's problem catalog.
type Problem struct {
	ID         string `yaml:"id" json:"id"`
	Title      string `yaml:"title" json:"title"`
	Summary    string `yaml:"summary,omitempty" json:"summary,omitempty"`
	ChaosLayer string `yaml:"chaosLayer" json:"chaosLayer"`
	Severity   string `yaml:"severity" json:"severity"`
}

// Badge is a concept mastery badge (FR-64).
type Badge struct {
	ID          string `yaml:"id" json:"id"`
	Title       string `yaml:"title" json:"title"`
	Concept     string `yaml:"concept" json:"concept"`
	Domain      string `yaml:"domain" json:"domain"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// Campaign is a multi-module arc (the capstone is the 4-day GaggleCorp saga).
type Campaign struct {
	Slug          string    `yaml:"slug" json:"slug"`
	Title         string    `yaml:"title" json:"title"`
	Tagline       string    `yaml:"tagline,omitempty" json:"tagline,omitempty"`
	Description   string    `yaml:"description" json:"description"`
	Capstone      bool      `yaml:"capstone,omitempty" json:"capstone,omitempty"`
	RecurringCast []string  `yaml:"recurringCast,omitempty" json:"recurringCast,omitempty"`
	ChapterList   []Chapter `yaml:"chapterList" json:"chapterList"`
}

// Chapter is one module in a campaign arc.
type Chapter struct {
	ID         string `yaml:"id" json:"id"`
	ModuleSlug string `yaml:"moduleSlug" json:"moduleSlug"`
	Title      string `yaml:"title" json:"title"`
	Summary    string `yaml:"summary,omitempty" json:"summary,omitempty"`
	DayIndex   int    `yaml:"dayIndex,omitempty" json:"dayIndex,omitempty"`
	Frame      string `yaml:"frame,omitempty" json:"frame,omitempty"`
}

// Issue is a validation finding (FR-99).
type Issue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
	Rule    string `json:"rule,omitempty"`
}

// Report is the result of validating a bundle.
type Report struct {
	Valid    bool    `json:"valid"`
	Errors   []Issue `json:"errors"`
	Warnings []Issue `json:"warnings"`
}
