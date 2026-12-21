//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what Progress — prints counts for every terminal and nonterminal state.

package cli

import (
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// Progress prints counts for every terminal and nonterminal state.
func Progress(ctx tangine.Context, b tangine.Backing) error {
	rt, err := tangine.Arg[*turnRuntime](ctx, b, "store")
	if err != nil {
		return err
	}

	return printProgress(rt.s, os.Stdout)
}
