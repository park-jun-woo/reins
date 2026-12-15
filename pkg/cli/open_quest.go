//ff:func feature=cli type=helper control=sequence
//ff:what OpenQuest — binds a consumer to a session without starting the legacy document interpreter.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// OpenQuest binds a consumer to a session without starting the legacy document interpreter.
func OpenQuest(ctx toulmin.Context, b toulmin.Backing) error {
	rt, err := toulmin.Arg[*turnRuntime](ctx, b, "store")
	if err != nil {
		return err
	}
	def, err := toulmin.Arg[gate.Definition](ctx, b, "def")
	if err != nil {
		return err
	}
	opts, err := toulmin.OptArg[*LoopOptions](ctx, b, "opts")
	if err != nil {
		return err
	}

	rt.def, rt.opts = def, opts
	return b.Set(ctx, "quest", &workflow{turnRuntime: rt})
}
