package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func (s *Server) ListContentSources(w http.ResponseWriter, r *http.Request, params api.ListContentSourcesParams) {
	list, err := s.content.Sources(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) AddContentSource(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.ContentSourceRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	ref := ""
	if req.Ref != nil {
		ref = *req.Ref
	}
	src, err := s.content.AddSource(r.Context(), req.RepoUrl, ref)
	httpx.Respond(w, http.StatusCreated, src, err)
}

func (s *Server) RemoveContentSource(w http.ResponseWriter, r *http.Request, sourceId api.SourceId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	err := s.content.RemoveSource(r.Context(), sourceId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) SyncContentSource(w http.ResponseWriter, r *http.Request, sourceId api.SourceId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	src, err := s.content.SyncSource(r.Context(), sourceId)
	httpx.Respond(w, http.StatusOK, src, err)
}

func (s *Server) ListModules(w http.ResponseWriter, r *http.Request, params api.ListModulesParams) {
	p := httpx.GetPrincipal(r.Context())
	list, err := s.content.Modules(r.Context(), func(m module.Module) bool {
		return m.UnlockGate == "" || p.IsHost()
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	// Apply optional catalog filters.
	filtered := list[:0]
	for _, m := range list {
		if params.Company != nil && m.CompanySlug != *params.Company {
			continue
		}
		if params.LengthBand != nil && m.LengthBand != *params.LengthBand {
			continue
		}
		if params.Frame != nil && !hasFrame(m.Frames, *params.Frame) {
			continue
		}
		filtered = append(filtered, m)
	}
	httpx.WriteJSON(w, http.StatusOK, filtered)
}

func (s *Server) GetModule(w http.ResponseWriter, r *http.Request, slug api.ModuleSlug, params api.GetModuleParams) {
	p := httpx.GetPrincipal(r.Context())
	m, err := s.content.GetModule(r.Context(), slug, p.IsHost())
	httpx.Respond(w, http.StatusOK, m, err)
}

func (s *Server) ListCompanies(w http.ResponseWriter, r *http.Request) {
	list, err := s.content.Companies(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) GetCompany(w http.ResponseWriter, r *http.Request, slug api.CompanySlug, params api.GetCompanyParams) {
	c, err := s.content.GetCompany(r.Context(), slug)
	httpx.Respond(w, http.StatusOK, c, err)
}

func (s *Server) ListRoles(w http.ResponseWriter, r *http.Request) {
	list, err := s.content.Roles(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) ListBadges(w http.ResponseWriter, r *http.Request, params api.ListBadgesParams) {
	list, err := s.content.Badges(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func hasFrame(frames []api.Frame, f api.Frame) bool {
	for _, x := range frames {
		if x == f {
			return true
		}
	}
	return false
}
