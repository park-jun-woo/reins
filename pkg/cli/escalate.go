//ff:func feature=cli type=helper control=sequence
//ff:what Escalate — use the configured fallback for this attempt only.

package cli

import (
	"fmt"
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func Escalate(ctx tangine.Context, b tangine.Backing) error {
	a, err := tangine.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}
	if a.run.opts == nil || a.run.opts.Escalate == nil {
		return fmt.Errorf("item %s: no escalation model configured", a.item.Key)
	}
	a.backend = a.run.opts.Escalate
	a.run.noteEscalation(a.item, os.Stdout)
	return nil
}
