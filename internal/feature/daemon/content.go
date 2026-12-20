package daemon

import (
	"net/http"
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

// validateContent validates a local content directory with the same
// pkg/content loader and rules the operator uses for /content/validate.
func (s *Server) validateContent(w http.ResponseWriter, r *http.Request) {
	var req api.LocalValidationRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	rep, err := ValidateLocalContent(req.Path)
	httpx.Respond(w, http.StatusOK, rep, err)
}

// ValidateLocalContent loads and validates the content directory at path.
func ValidateLocalContent(path string) (api.ValidationReport, error) {
	if path == "" {
		return api.ValidationReport{}, apperr.BadRequest(apperr.CodeInvalidRequest, "path is required")
	}
	if fi, err := os.Stat(path); err != nil || !fi.IsDir() {
		return api.ValidationReport{}, apperr.BadRequest(apperr.CodeInvalidRequest, "path is not a readable directory")
	}
	b, err := pkgcontent.LoadFS(os.DirFS(path), ".")
	if err != nil {
		return api.ValidationReport{}, apperr.BadRequest(apperr.CodeValidation, err.Error())
	}
	rep := pkgcontent.Validate(b)
	out := api.ValidationReport{Valid: rep.Valid, Errors: issues(rep.Errors), Warnings: issues(rep.Warnings)}
	n := func(v int) *int { return &v }
	out.Found.Modules = n(len(b.Modules))
	out.Found.ChaosPacks = n(len(b.ChaosPacks))
	out.Found.Roles = n(len(b.Roles))
	out.Found.Skins = n(len(b.Skins))
	out.Found.ScoringVariants = n(len(b.ScoringVariants))
	return out, nil
}

func issues(in []pkgcontent.Issue) []api.ValidationIssue {
	out := make([]api.ValidationIssue, 0, len(in))
	for _, i := range in {
		iss := api.ValidationIssue{Path: i.Path, Message: i.Message}
		if i.Rule != "" {
			rule := i.Rule
			iss.Rule = &rule
		}
		out = append(out, iss)
	}
	return out
}
