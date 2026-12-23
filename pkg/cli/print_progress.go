//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what printProgress — writes status output for both CLI entrypoints.

package cli

import (
	"fmt"
	"io"

	"github.com/park-jun-woo/tomun/pkg/quest"
)

func printProgress(s *quest.Session, out io.Writer) error {
	prog := s.Progress()
	for _, st := range []quest.State{quest.TODO, quest.PASS, quest.REVIEW, quest.DONE, quest.SKIPPED, quest.BLOCKED} {
		fmt.Fprintf(out, "%-8s %d\n", st, prog[st])
	}
	fmt.Fprintf(out, "%-8s %d\n", "TOTAL", len(s.Items))
	return nil
}
