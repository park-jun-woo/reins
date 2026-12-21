//ff:func feature=cli type=helper control=sequence
//ff:what LoopSummary — reports the number of items that became terminal.

package cli

import (
	"fmt"
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// LoopSummary reports the number of items that became terminal.
func LoopSummary(ctx tangine.Context, b tangine.Backing) error {
	w, err := tangine.Arg[*workflow](ctx, b, "quest")
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(os.Stdout, "loop: processed %d item(s)\n", w.processed)
	return err
}
