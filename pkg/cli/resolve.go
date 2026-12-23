//ff:func feature=cli type=helper control=sequence
//ff:what Resolve — checks the reported outcome against the TANGDOWN case before persistence.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// Resolve checks the reported outcome against the TANGDOWN case before persistence.
func Resolve(ctx tangine.Context, b tangine.Backing) error {
	a, err := tangine.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}
	v, err := tangine.Arg[quest.Verdict](ctx, b, "verdict")
	if err != nil {
		return err
	}

	if a.approved != (v.Outcome == quest.OutPass) {
		return fmt.Errorf("item %s: gate outcome contradicts the submission case", a.item.Key)
	}
	a.verdict = &v
	return nil
}
