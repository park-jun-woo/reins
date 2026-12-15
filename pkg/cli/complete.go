//ff:func feature=cli type=helper control=sequence
//ff:what Complete — requests a model completion and separates generation outages from submissions.

package cli

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Complete requests a model completion and separates generation outages from submissions.
func Complete(ctx toulmin.Context, b toulmin.Backing) error {
	a, err := toulmin.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}
	system, err := toulmin.Arg[string](ctx, b, "system")
	if err != nil {
		return err
	}
	prompt, err := toulmin.Arg[string](ctx, b, "prompt")
	if err != nil {
		return err
	}

	text, genErr := a.run.generator(a.item).Complete(system, prompt)
	a.generationErr = genErr
	if err = b.Set(ctx, "failed", genErr != nil); err != nil {
		return err
	}
	if genErr != nil {
		return b.Set(ctx, "submissions", [][]byte{})
	}
	return b.Set(ctx, "submissions", [][]byte{[]byte(text)})
}
