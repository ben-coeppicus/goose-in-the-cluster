package daemon

import (
	"context"
	"net/http"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) getProfile(w http.ResponseWriter, r *http.Request) {
	if s.d.Store == nil {
		httpx.WriteError(w, notConfigured("local store"))
		return
	}
	p, err := s.sessions.loadProfile(r.Context())
	httpx.Respond(w, http.StatusOK, p, err)
}

// updateProfile serves PUT and PATCH /local/profile.
func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request) {
	if s.d.Store == nil {
		httpx.WriteError(w, notConfigured("local store"))
		return
	}
	var patch api.LocalProfilePatch
	if err := httpx.BindJSON(r, &patch); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p, err := s.sessions.mutateProfile(r.Context(), func(p *api.LocalProfile) { applyPatch(p, patch) })
	httpx.Respond(w, http.StatusOK, p, err)
}

// deleteProfile erases all local data (FR-90): profile, session history, and
// the session tokens in the keychain. The live connection is dropped.
func (s *Server) deleteProfile(w http.ResponseWriter, r *http.Request) {
	if s.d.Store == nil {
		httpx.WriteError(w, notConfigured("local store"))
		return
	}
	res, err := s.sessions.DeleteLocalData(r.Context())
	httpx.Respond(w, http.StatusOK, res, err)
}

// exportProfile is the full local export; keychain tokens are never included.
func (s *Server) exportProfile(w http.ResponseWriter, r *http.Request) {
	if s.d.Store == nil {
		httpx.WriteError(w, notConfigured("local store"))
		return
	}
	p, err := s.sessions.loadProfile(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	items, err := s.sessions.List(r.Context())
	httpx.Respond(w, http.StatusOK, api.LocalProfileExport{
		ExportedAt: time.Now().UTC(), Profile: p, Sessions: items,
	}, err)
}

// DeleteLocalData removes the profile, session rows and their keychain tokens.
func (s *Sessions) DeleteLocalData(ctx context.Context) (api.DataDeletionResult, error) {
	s.detach()
	rows, err := s.d.Store.Q.ListLocalSessions(ctx)
	if err != nil {
		return api.DataDeletionResult{}, err
	}
	s.profMu.Lock()
	defer s.profMu.Unlock()
	for _, r := range rows {
		if s.d.Keychain != nil {
			_ = s.d.Keychain.Delete(tokenKey(r.SessionID))
		}
		if err := s.d.Store.Q.DeleteLocalSession(ctx, r.SessionID); err != nil {
			return api.DataDeletionResult{}, err
		}
	}
	if err := s.d.Store.Q.DeleteLocalProfile(ctx); err != nil {
		return api.DataDeletionResult{}, err
	}
	return api.DataDeletionResult{Deleted: true, DeletedAt: time.Now().UTC()}, nil
}
