//ff:func feature=cli type=helper control=sequence
//ff:what Complete — requests a model completion and separates generation outages from submissions.

package cli

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

// Complete requests a model completion and separates generation outages from submissions.
func Complete(ctx tangine.Context, b tangine.Backing) error {
	a, err := tangine.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}
	system, err := tangine.Arg[string](ctx, b, "system")
	if err != nil {
		return err
	}
	prompt, err := tangine.Arg[string](ctx, b, "prompt")
	if err != nil {
		return err
	}

	backend := a.backend
	// Older generated consumer workflows call Complete without Candidates.
	if backend == nil {
		backend = a.run.generator(a.item)
	}
	text, genErr := backend.Complete(system, prompt)
	a.generationErr = genErr
	if err = b.Set(ctx, "failed", genErr != nil); err != nil {
		return err
	}
	if genErr != nil {
		return b.Set(ctx, "submissions", [][]byte{})
	}
	return b.Set(ctx, "submissions", [][]byte{[]byte(text)})
}
