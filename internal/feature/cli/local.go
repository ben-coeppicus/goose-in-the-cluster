package cli

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
)

// local is the player's on-disk state shared with the daemon: the localstore
// and the OS keychain, both under the data dir.
type local struct {
	dataDir string
	st      *localstore.Store
	kc      *keychain.Keychain
}

// close releases the local store.
func (l *local) close() { _ = l.st.Close() }

// sessionTokenKey mirrors the daemon's keychain key for a session token.
func sessionTokenKey(sessionID string) string { return "session-token-" + sessionID }

// openLocal opens the local store and keychain under the data dir.
func openLocal(cmd *cobra.Command) (*local, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	st, err := localstore.Open(cmd.Context(), filepath.Join(dataDir, "goose.db"))
	if err != nil {
		return nil, fmt.Errorf("open local store: %w", err)
	}
	return &local{dataDir: dataDir, st: st, kc: keychain.New(dataDir)}, nil
}

// errNoSession is returned when a command needs a joined session.
var errNoSession = errors.New("no active session: run `goose session join JOIN_CODE --operator-url URL` first")
