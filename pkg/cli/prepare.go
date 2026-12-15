//ff:func feature=cli type=helper control=sequence
//ff:what Prepare — measures one submission, supplying a gate input unless preparation ended it.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Prepare measures one submission, supplying a gate input unless preparation ended it.
func Prepare(ctx toulmin.Context, b toulmin.Backing) error {
	a, err := toulmin.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}
	raw, err := toulmin.Arg[[]byte](ctx, b, "raw")
	if err != nil {
		return err
	}

	w := a.run
	ground, short, err := w.def.Prepare(w.s, a.item, raw, w.backend != nil)
	if err != nil {
		return err
	}
	if short != nil {
		if short.Outcome == quest.OutPass {
			return fmt.Errorf("item %s: Prepare cannot bypass the PASS gate", a.item.Key)
		}
		a.verdict = short
		return b.Set(ctx, "gates", []gate.Context{})
	}
	return b.Set(ctx, "gates", []gate.Context{ground})
}
