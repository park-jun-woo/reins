//ff:func feature=cli type=helper control=sequence
//ff:what Turns — exposes a cancellable stream of attempts, rereading item state after each yield.

package cli

import (
	"context"
	"fmt"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/tangine/tangine/go/pkg/tangine"
)

const defaultLoopModel = "ollama:gemma4:e4b"

// Turns supports consumers generated before the shared recovery case.
func Turns(ctx tangine.Context, b tangine.Backing) error {
	return openTurns(ctx, b, true)
}

// Candidates exposes every pending item to the Tangdown recovery case.
func Candidates(ctx tangine.Context, b tangine.Backing) error {
	return openTurns(ctx, b, false)
}

func openTurns(ctx tangine.Context, b tangine.Backing, legacy bool) error {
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
	stream := w.turns(limit)
	return b.Set(ctx, "turns", func(ctx context.Context, yield func(any) error) error {
		return stream(ctx, func(v any) error {
			a := v.(*attempt)
			if !legacy {
				a.backend = w.backend
			} else if a.Tries >= a.TryLimit {
				return a.recoverExhausted()
			}
			return yield(a)
		})
	})
}
