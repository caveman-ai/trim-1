package trim

import (
	"fmt"
	"strings"
)

// addReadGutter prefixes each line with a Claude Code Read-style line-number
// gutter ("     1→"), the shape agents see when a file is read.
func addReadGutter(src string) string {
	lines := strings.Split(strings.TrimSuffix(src, "\n"), "\n")
	var b strings.Builder
	for i, ln := range lines {
		fmt.Fprintf(&b, "%6d→%s\n", i+1, ln)
	}
	return b.String()
}
