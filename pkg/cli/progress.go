//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what Progress — prints counts for every terminal and nonterminal state.

package cli

import (
	"os"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Progress prints counts for every terminal and nonterminal state.
func Progress(ctx toulmin.Context, b toulmin.Backing) error {
	rt, err := toulmin.Arg[*turnRuntime](ctx, b, "store")
	if err != nil {
		return err
	}

	return printProgress(rt.s, os.Stdout)
}
