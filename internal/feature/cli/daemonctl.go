package cli

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
)

// daemonController starts and stops the background daemon process. It is an
// interface so command tests never spawn real processes.
type daemonController interface {
	// ensure makes sure a daemon serves addr; restart replaces a running one
	// (so it resumes the newest session).
	ensure(ctx context.Context, dataDir, addr string, restart bool) error
	// stop terminates the daemon recorded in the pid file, reporting whether
	// one was running.
	stop(ctx context.Context, dataDir string) (bool, error)
}

// daemonCtl is the process-wide controller; tests replace it.
var daemonCtl daemonController = procController{}

// daemonAddr resolves the daemon address: --addr, else daemon.addr.
func daemonAddr(cmd *cobra.Command) (string, error) {
	if v, _ := cmd.Flags().GetString("addr"); v != "" {
		return v, nil
	}
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return "", err
	}
	return cfg.Daemon.Addr, nil
}

// daemonUp reports whether a goose daemon answers on addr.
func daemonUp(ctx context.Context, addr string) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/healthz", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func pidPath(dataDir string) string { return filepath.Join(dataDir, "daemon.pid") }

func writePID(dataDir string, pid int) error {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(pidPath(dataDir), []byte(strconv.Itoa(pid)), 0o600)
}

func removePID(dataDir string) { _ = os.Remove(pidPath(dataDir)) }

func readPID(dataDir string) (int, bool) {
	b, err := os.ReadFile(pidPath(dataDir))
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	return pid, err == nil && pid > 0
}

// procController is the real controller: it re-execs this binary as
// `goose daemon`, detached in its own process group, logging to daemon.log.
type procController struct{}

func (procController) ensure(ctx context.Context, dataDir, addr string, restart bool) error {
	if daemonUp(ctx, addr) {
		if !restart {
			return nil
		}
		if _, err := (procController{}).stop(ctx, dataDir); err != nil {
			return err
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate goose binary: %w", err)
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return err
	}
	logf, err := os.OpenFile(filepath.Join(dataDir, "daemon.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = logf.Close() }()
	c := exec.Command(exe, "daemon", "--addr", addr)
	c.Stdout, c.Stderr, c.Stdin = logf, logf, nil
	detach(c)
	if err := c.Start(); err != nil {
		return fmt.Errorf("start daemon: %w", err)
	}
	_ = c.Process.Release()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if daemonUp(ctx, addr) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(150 * time.Millisecond):
		}
	}
	return fmt.Errorf("daemon did not become ready on %s; see %s", addr, filepath.Join(dataDir, "daemon.log"))
}

func (procController) stop(ctx context.Context, dataDir string) (bool, error) {
	pid, ok := readPID(dataDir)
	if !ok {
		return false, nil
	}
	p, err := os.FindProcess(pid)
	if err != nil || !processAlive(p) {
		removePID(dataDir)
		return false, nil
	}
	if err := terminate(p); err != nil {
		return false, fmt.Errorf("stop daemon (pid %d): %w", pid, err)
	}
	for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); {
		if !processAlive(p) {
			removePID(dataDir)
			return true, nil
		}
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return true, fmt.Errorf("daemon (pid %d) did not exit in time", pid)
}
