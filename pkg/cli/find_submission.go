//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what FindSubmission — loads a manual submission for one still-open item.

package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// FindSubmission loads a manual submission for one still-open item.
func FindSubmission(ctx toulmin.Context, b toulmin.Backing) error {
	w, err := toulmin.Arg[*workflow](ctx, b, "quest")
	if err != nil {
		return err
	}
	key, err := toulmin.Arg[string](ctx, b, "key")
	if err != nil {
		return err
	}
	path, err := toulmin.OptArg[string](ctx, b, "in")
	if err != nil {
		return err
	}

	if key == "" {
		return fmt.Errorf("--key is required")
	}
	it, err := w.s.Find(key)
	if err != nil {
		return err
	}
	if it.State != quest.TODO {
		return fmt.Errorf("item %s is %s, not TODO", key, it.State)
	}
	var raw []byte
	if path == "" || path == "-" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return err
	}
	if err = b.Set(ctx, "raw", raw); err != nil {
		return err
	}
	return b.Set(ctx, "turn", &attempt{run: w, item: it})
}
