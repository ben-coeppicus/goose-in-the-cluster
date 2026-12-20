package cli

import (
	"bufio"
	"io"

	"github.com/spf13/cobra"
)

// stdin returns the command's input wrapped (once) in a shared buffered
// reader, so consecutive prompts do not lose each other's buffered bytes.
func stdin(cmd *cobra.Command) io.Reader {
	in := cmd.InOrStdin()
	if _, ok := in.(*bufio.Reader); ok {
		return in
	}
	br := bufio.NewReader(in)
	cmd.SetIn(br)
	return br
}
