//ff:func feature=cli type=helper control=sequence
//ff:what Prepare — measures one submission, supplying a gate input unless preparation ended it.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/tomun/pkg/gate"
	"github.com/park-jun-woo/tomun/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// Prepare measures one submission, supplying a gate input unless preparation ended it.
func Prepare(ctx tangine.Context, b tangine.Backing) error {
	a, err := tangine.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}
	raw, err := tangine.Arg[[]byte](ctx, b, "raw")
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
