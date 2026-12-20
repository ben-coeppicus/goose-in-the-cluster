package cli

import (
	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/doctor"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
)

// warnIncompatible prints a warning when the operator's version does not match
// this CLI's major.minor (the operator is authoritative; FR-6/82).
func warnIncompatible(cmd *cobra.Command, operatorVersion string) {
	if operatorVersion == "" {
		return
	}
	if ok, detail := doctor.Compatible(buildinfo.Version, operatorVersion); !ok {
		cliui.Warn(cmd.ErrOrStderr(), "version mismatch: %s", detail)
	}
}
