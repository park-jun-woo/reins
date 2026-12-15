//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what printCatalog — writes rules output for both CLI entrypoints.

package cli

import (
	"fmt"
	"io"

	"github.com/park-jun-woo/reins/pkg/gate"
)

func printCatalog(def gate.Definition, out io.Writer) error {
	for _, m := range gate.Catalog(def.Rules()) {
		fmt.Fprintf(out, "%-6s %-24s %s\n", m.Level, m.ID, m.Desc)
	}
	return nil
}
