//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what FindSubmission — loads a manual submission for one still-open item.

package cli

import (
	"fmt"
	"os"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// FindSubmission loads a manual submission for one still-open item.
func FindSubmission(ctx tangine.Context, b tangine.Backing) error {
	w, err := tangine.Arg[*workflow](ctx, b, "quest")
	if err != nil {
		return err
	}
	key, err := tangine.Arg[string](ctx, b, "key")
	if err != nil {
		return err
	}
	path, err := tangine.OptArg[string](ctx, b, "in")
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
	raw, err := readSubmission(os.Stdin, path)
	if err != nil {
		return err
	}
	if err = b.Set(ctx, "raw", raw); err != nil {
		return err
	}
	return b.Set(ctx, "turn", newAttempt(w, it))
}
