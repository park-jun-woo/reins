//ff:func feature=cli type=helper control=sequence
//ff:what NextPrompt — renders a read-only prompt with prior-failure feedback.

package cli

import (
	"fmt"
	"os"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// NextPrompt renders a read-only prompt with prior-failure feedback.
func NextPrompt(ctx toulmin.Context, b toulmin.Backing) error {
	w, err := toulmin.Arg[*workflow](ctx, b, "quest")
	if err != nil {
		return err
	}

	it := w.s.NextTODO()
	if it == nil {
		_, err = fmt.Fprintln(os.Stdout, "no TODO items remaining")
		return err
	}
	_, prompt, err := composeFromLog(w.def, w.opts, w.s, it)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(os.Stdout, prompt)
	return err
}
