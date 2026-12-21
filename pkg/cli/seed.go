//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what Seed — adds only new keys from the domain-specific source.

package cli

import (
	"fmt"
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// Seed adds only new keys from the domain-specific source.
func Seed(ctx tangine.Context, b tangine.Backing) error {
	w, err := tangine.Arg[*workflow](ctx, b, "quest")
	if err != nil {
		return err
	}
	inputs, err := tangine.OptArg[[]any](ctx, b, "inputs")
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
