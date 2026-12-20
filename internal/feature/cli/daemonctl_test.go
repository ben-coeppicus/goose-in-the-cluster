package cli

import (
	"context"
	"os"
	"testing"
)

func TestPIDFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if _, ok := readPID(dir); ok {
		t.Fatal("no pid file yet")
	}
	if err := writePID(dir, 4242); err != nil {
		t.Fatal(err)
	}
	if pid, ok := readPID(dir); !ok || pid != 4242 {
		t.Fatalf("pid = %d, %v", pid, ok)
	}
	removePID(dir)
	if _, ok := readPID(dir); ok {
		t.Fatal("pid file should be gone")
	}
}

func TestProcControllerStopIgnoresStalePID(t *testing.T) {
	dir := t.TempDir()
	stopped, err := procController{}.stop(context.Background(), dir)
	if err != nil || stopped {
		t.Fatalf("no pid file: %v %v", stopped, err)
	}
	// A pid that is certainly not alive: our own pid-space maximum.
	if err := writePID(dir, 1<<22-1); err != nil {
		t.Fatal(err)
	}
	stopped, err = procController{}.stop(context.Background(), dir)
	if err != nil || stopped {
		t.Fatalf("stale pid: %v %v", stopped, err)
	}
	if _, statErr := os.Stat(pidPath(dir)); statErr == nil {
		t.Fatal("stale pid file should be removed")
	}
}

func TestProcControllerEnsureNoopWhenUp(t *testing.T) {
	fakeDaemonAddr(t, nil)
	cmdAddr := os.Getenv("GOOSE_DAEMON_ADDR")
	if err := (procController{}).ensure(context.Background(), t.TempDir(), cmdAddr, false); err != nil {
		t.Fatalf("a running daemon must not be respawned: %v", err)
	}
}
