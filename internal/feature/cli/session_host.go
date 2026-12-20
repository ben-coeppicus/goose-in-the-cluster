package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// hostKeyKey is the keychain key under which a session's host key is kept.
func hostKeyKey(sessionID string) string { return "host-key-" + sessionID }

// hostJoin describes a host session registered locally.
type hostJoin struct {
	Session api.Session
	Token   api.TokenResponse
}

// registerHost authenticates as host with the host key, stores the host token
// (and the key) in the OS keychain and records the session locally, so the
// daemon resumes it like any held seat.
func registerHost(ctx context.Context, l *local, url, hostKey, kubeconfig, provisionJobID string) (hostJoin, error) {
	anon, err := opclient.NewClient(url, nil)
	if err != nil {
		return hostJoin{}, fmt.Errorf("invalid operator URL %q: %w", url, err)
	}
	tr, err := anon.HostLogin(ctx, hostKey)
	if err != nil {
		return hostJoin{}, fmt.Errorf("host login at %s: %w", url, err)
	}
	authed, err := opclient.NewClient(url, opclient.StaticToken(tr.Token))
	if err != nil {
		return hostJoin{}, err
	}
	sess, err := authed.Session(ctx)
	if err != nil {
		return hostJoin{}, fmt.Errorf("read session: %w", err)
	}
	if err := l.kc.Set(sessionTokenKey(sess.Id), tr.Token); err != nil {
		return hostJoin{}, fmt.Errorf("store host token: %w", err)
	}
	if err := l.kc.Set(hostKeyKey(sess.Id), hostKey); err != nil {
		return hostJoin{}, fmt.Errorf("store host key: %w", err)
	}
	if err := recordHostSession(ctx, l, sess, url, kubeconfig, provisionJobID); err != nil {
		return hostJoin{}, err
	}
	return hostJoin{Session: sess, Token: tr}, nil
}

func recordHostSession(ctx context.Context, l *local, sess api.Session, url, kubeconfig, jobID string) error {
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	joined := ts
	if prev, err := l.st.Q.GetLocalSession(ctx, sess.Id); err == nil {
		joined = prev.JoinedAt
	}
	if _, err := l.st.Q.UpsertLocalSession(ctx, localgen.UpsertLocalSessionParams{
		SessionID: sess.Id, Name: ptr.Deref(sess.Settings.Name), OperatorUrl: url, JoinedAt: joined, LastSeenAt: ts,
	}); err != nil {
		return fmt.Errorf("record session: %w", err)
	}
	return l.st.Q.SetLocalSessionRuntime(ctx, localgen.SetLocalSessionRuntimeParams{
		KubeconfigPath: kubeconfig, ProvisionJobID: jobID, DisplayName: "host",
		IsHost: 1, LastSeenAt: ts, SessionID: sess.Id,
	})
}
