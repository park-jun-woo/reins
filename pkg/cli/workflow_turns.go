//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what workflowTurns — yields only TODO items and halts immediately if a turn made no durable progress.

package cli

import (
	"context"
)

func (w *workflow) turns(limit int64) func(context.Context, func(any) error) error {
	return func(ctx context.Context, yield func(any) error) error {
		for limit == 0 || w.processed < limit {
			if err := ctx.Err(); err != nil {
				return err
			}
			item := w.s.NextTODO()
			if item == nil {
				return nil
			}
			if err := w.advance(item, yield); err != nil {
				return err
			}
			if item.State.Terminal() {
				w.processed++
			}
		}
		return nil
	}
}
