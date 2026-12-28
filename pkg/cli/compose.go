//ff:func feature=cli type=helper control=sequence
//ff:what Compose — assembles the system and user prompts from the latest judged attempt.

package cli

import (
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// Compose assembles the system and user prompts from the latest judged attempt.
func Compose(ctx tangine.Context, b tangine.Backing) error {
	a, err := tangine.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}

	w := a.run
	if a.backend == nil {
		w.noteEscalation(a.item, os.Stdout)
	}
	system, prompt, err := composeFromLog(w.def, w.opts, w.s, a.item)
	if err != nil {
		return err
	}
	if err = b.Set(ctx, "system", system); err != nil {
		return err
	}
	return b.Set(ctx, "prompt", prompt)
}
