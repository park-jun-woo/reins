//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what Seed — adds only new keys from the domain-specific source.

package cli

import (
	"fmt"
	"os"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Seed adds only new keys from the domain-specific source.
func Seed(ctx toulmin.Context, b toulmin.Backing) error {
	w, err := toulmin.Arg[*workflow](ctx, b, "quest")
	if err != nil {
		return err
	}
	inputs, err := toulmin.OptArg[[]any](ctx, b, "inputs")
	if err != nil {
		return err
	}

	args := make([]string, len(inputs))
	for i, v := range inputs {
		text, ok := v.(string)
		if !ok {
			return fmt.Errorf("scan: expected string input %d", i+1)
		}
		args[i] = text
	}
	items, err := w.def.Seed(args)
	if err != nil {
		return err
	}
	return saveSeed(w.s, items, w.sessionPath, os.Stdout)
}
