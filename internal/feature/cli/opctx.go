package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
)

// clientFor resolves "the current session" — the newest non-ended local
// session, or the one named by --session — and returns an operator client
// authenticated with that session's keychain token. The token is read on every
// request, so refreshes by the daemon apply immediately. The second return is
// a cleanup func the caller must run (it closes the local store).
func clientFor(cmd *cobra.Command) (*opclient.Client, func(), error) {
	l, err := openLocal(cmd)
	if err != nil {
		return nil, nil, err
	}
	row, err := currentSession(cmd, l)
	if err != nil {
		l.close()
		return nil, nil, err
	}
	client, err := clientForSession(l, row)
	if err != nil {
		l.close()
		return nil, nil, err
	}
	return client, l.close, nil
}

// clientForSession builds an operator client for a stored session; the token
// is read from the keychain on every request.
func clientForSession(l *local, row localgen.LocalSession) (*opclient.Client, error) {
	client, err := opclient.NewClient(row.OperatorUrl, opclient.TokenFunc(func(context.Context) (string, error) {
		tok, err := l.kc.Get(sessionTokenKey(row.SessionID))
		if err != nil {
			return "", nil // unauthenticated; the operator answers 401
		}
		return tok, nil
	}))
	if err != nil {
		return nil, fmt.Errorf("operator client: %w", err)
	}
	return client, nil
}

// currentSession picks the active local session.
func currentSession(cmd *cobra.Command, l *local) (localgen.LocalSession, error) {
	ctx := cmd.Context()
	if id, _ := cmd.Flags().GetString("session"); id != "" {
		row, err := l.st.Q.GetLocalSession(ctx, id)
		if err != nil {
			return row, fmt.Errorf("session %q not found locally (see `goose session list`)", id)
		}
		return row, nil
	}
	rows, err := l.st.Q.ListActiveLocalSessions(ctx)
	if err != nil {
		return localgen.LocalSession{}, err
	}
	if len(rows) == 0 {
		return localgen.LocalSession{}, errNoSession
	}
	return rows[0], nil
}
