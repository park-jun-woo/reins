//ff:func feature=cli type=helper control=sequence
//ff:what Resolve — checks the reported outcome against the TANGO case before persistence.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Resolve checks the reported outcome against the TANGO case before persistence.
func Resolve(ctx toulmin.Context, b toulmin.Backing) error {
	a, err := toulmin.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}
	v, err := toulmin.Arg[quest.Verdict](ctx, b, "verdict")
	if err != nil {
		return err
	}

	if a.approved != (v.Outcome == quest.OutPass) {
		return fmt.Errorf("item %s: gate outcome contradicts the submission case", a.item.Key)
	}
	a.verdict = &v
	return nil
}
