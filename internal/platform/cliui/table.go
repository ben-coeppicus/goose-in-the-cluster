package cliui

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Table prints rows under bold headers using aligned columns.
func Table(w io.Writer, headers []string, rows [][]string) {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, titleStyle.Render(strings.Join(headers, "\t")))
	for _, r := range rows {
		_, _ = fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	_ = tw.Flush()
}
