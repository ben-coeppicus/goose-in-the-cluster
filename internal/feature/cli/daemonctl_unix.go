//go:build !windows

package cli

import (
	"os"
	"os/exec"
	"syscall"
)

// detach puts the child in its own process group so it outlives this command
// and is not hit by the terminal's Ctrl-C.
func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func processAlive(p *os.Process) bool { return p.Signal(syscall.Signal(0)) == nil }

func terminate(p *os.Process) error { return p.Signal(syscall.SIGTERM) }
