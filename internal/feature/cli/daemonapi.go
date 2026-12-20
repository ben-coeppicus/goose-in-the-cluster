package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// errDaemonDown is returned when the local daemon is not reachable.
var errDaemonDown = errors.New("the goose daemon is not running (start it with `goose daemon`, or join a session)")

// localAPI returns a client for the daemon's /local endpoints.
func localAPI(cmd *cobra.Command) (*api.ClientWithResponses, error) {
	addr, err := daemonAddr(cmd)
	if err != nil {
		return nil, err
	}
	if !daemonUp(cmd.Context(), addr) {
		return nil, errDaemonDown
	}
	return api.NewClientWithResponses("http://" + addr + opclient.APIPrefix)
}

// localState fetches GET /local/state.
func localState(cmd *cobra.Command) (api.LocalState, error) {
	c, err := localAPI(cmd)
	if err != nil {
		return api.LocalState{}, err
	}
	r, err := c.GetLocalStateWithResponse(cmd.Context())
	if err != nil {
		return api.LocalState{}, err
	}
	if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
		return api.LocalState{}, err
	}
	if r.JSON200 == nil {
		return api.LocalState{}, fmt.Errorf("daemon returned an empty state")
	}
	return *r.JSON200, nil
}

// localSessions fetches GET /local/sessions.
func localSessions(cmd *cobra.Command) ([]api.LocalSessionRef, error) {
	c, err := localAPI(cmd)
	if err != nil {
		return nil, err
	}
	r, err := c.ListLocalSessionsWithResponse(cmd.Context())
	if err != nil {
		return nil, err
	}
	if err := opclient.Check(r.StatusCode(), r.Body); err != nil {
		return nil, err
	}
	if r.JSON200 == nil {
		return nil, fmt.Errorf("daemon returned an empty session list")
	}
	return r.JSON200.Items, nil
}
