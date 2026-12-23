//ff:func feature=cli type=helper control=sequence
//ff:what OpenQuest — binds a consumer to a session.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// OpenQuest binds a consumer to a session.
func OpenQuest(ctx tangine.Context, b tangine.Backing) error {
	rt, err := tangine.Arg[*turnRuntime](ctx, b, "store")
	if err != nil {
		return err
	}
	def, err := tangine.Arg[gate.Definition](ctx, b, "def")
	if err != nil {
		return err
	}
	opts, err := tangine.OptArg[*LoopOptions](ctx, b, "opts")
	if err != nil {
		return err
	}

	rt.def, rt.opts = def, opts
	return b.Set(ctx, "quest", &workflow{turnRuntime: rt})
}
