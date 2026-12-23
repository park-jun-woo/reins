//ff:func feature=cli type=helper control=sequence
//ff:what Turns — exposes a cancellable stream of attempts, rereading item state after each yield.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/tomun/pkg/llm"
	"github.com/tangine/tangine/go/pkg/tangine"
)

const defaultLoopModel = "ollama:gemma4:e4b"

func Turns(ctx tangine.Context, b tangine.Backing) error {
	w, err := tangine.Arg[*workflow](ctx, b, "quest")
	if err != nil {
		return err
	}
	limit, err := tangine.OptArg[int64](ctx, b, "limit")
	if err != nil {
		return err
	}
	model, err := tangine.OptArg[string](ctx, b, "model")
	if err != nil {
		return err
	}

	if limit < 0 {
		return fmt.Errorf("max-items cannot be negative")
	}
	if w.opts == nil {
		return fmt.Errorf("the consumer did not configure automatic generation")
	}
	w.backend = w.opts.LLM
	if w.backend == nil {
		if model == "" {
			model = w.opts.DefaultModel
		}
		if model == "" {
			model = defaultLoopModel
		}
		w.backend, err = llm.FromFlag(model)
		if err != nil {
			return err
		}
	}
	return b.Set(ctx, "turns", w.turns(limit))
}
