package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// jobPollInterval is how often provisioning jobs are polled.
var jobPollInterval = 500 * time.Millisecond

// waitForJob polls a provisioning job to a terminal state, printing progress.
func waitForJob(ctx context.Context, p provisioner, jobID string, out io.Writer) (api.ProvisionJob, error) {
	last := ""
	for {
		job, err := p.GetJob(ctx, jobID)
		if err != nil {
			return job, err
		}
		if stage := ptr.Deref(job.Stage); stage != last {
			cliui.Muted(out, "  [%s] %.0f%%", stage, job.Progress)
			last = stage
		}
		switch job.State {
		case api.JobStateSucceeded, api.JobStateFailed, api.JobStateDestroyed:
			return job, nil
		}
		select {
		case <-ctx.Done():
			return job, ctx.Err()
		case <-time.After(jobPollInterval):
		}
	}
}

// jobError turns a failed job into an actionable error.
func jobError(what string, job api.ProvisionJob) error {
	if job.State != api.JobStateFailed {
		return nil
	}
	return fmt.Errorf("%s failed: %s (inspect with `goose session destroy %s` to clean up)", what, ptr.Deref(job.Error), job.Id)
}
