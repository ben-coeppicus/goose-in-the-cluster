package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-logr/logr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/metrics"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
)

// httpRunnable serves the API + web apps under the manager lifecycle.
type httpRunnable struct {
	srv *http.Server
	log logr.Logger
}

func (h *httpRunnable) Start(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		h.log.Info("api + web listening", "addr", h.srv.Addr)
		if err := h.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return h.srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

// maintenance drains metrics and trims expired state periodically.
type maintenance struct {
	st      *store.Store
	metrics *metrics.Service
	cluster *cluster.Service
	log     logr.Logger
}

func (m *maintenance) Start(ctx context.Context) error {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := m.metrics.Drain(ctx); err != nil {
				m.log.V(1).Info("metrics drain", "err", err.Error())
			}
			_ = m.cluster.Trim(ctx, 24*time.Hour)
			cutoff := time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339)
			_ = m.st.Q.DeleteExpiredIdempotencyKeys(ctx, cutoff)
			_ = m.st.Q.DeleteExpiredTokens(ctx, &cutoff)
			_ = m.st.Q.DeleteExpiredOIDCStates(ctx, cutoff)
		}
	}
}
