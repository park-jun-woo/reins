//ff:func feature=cli type=helper control=sequence
//ff:what RecoverExhausted — apply the loop's recovery decision before prompting a model.

package cli

import (
	"fmt"
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func RecoverExhausted(ctx tangine.Context, b tangine.Backing) error {
	a, err := tangine.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}
	if a.recorded || a.item.State != quest.TODO {
		return fmt.Errorf("item %s: expected a pending attempt", a.item.Key)
	}
	if err := a.recoverExhausted(); err != nil {
		return err
	}
	// Reset both outputs of Complete when this turn skips generation.
	if err := b.Set(ctx, "failed", false); err != nil {
		return err
	}
	return b.Set(ctx, "submissions", [][]byte{})
}

func (a *attempt) recoverExhausted() error {
	quest.LockDone(a.item, time.Now().UTC().Format(time.RFC3339))
	if err := a.run.s.Save(a.run.sessionPath); err != nil {
		return err
	}
	a.recorded = true
	return nil
}
