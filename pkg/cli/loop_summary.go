//ff:func feature=cli type=helper control=sequence
//ff:what LoopSummary — reports the number of items that became terminal.

package cli

import (
	"fmt"
	"os"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// LoopSummary reports the number of items that became terminal.
func LoopSummary(ctx toulmin.Context, b toulmin.Backing) error {
	w, err := toulmin.Arg[*workflow](ctx, b, "quest")
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(os.Stdout, "loop: processed %d item(s)\n", w.processed)
	return err
}
