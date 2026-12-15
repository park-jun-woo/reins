//ff:func feature=cli type=helper control=sequence
//ff:what workflowAdvance — recovers old exhausted sessions and rejects unrecorded turns.

package cli

import (
	"fmt"
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
)

func (w *workflow) advance(it *quest.Item, yield func(any) error) error {
	if it.Tries >= quest.MaxTries {
		quest.LockDone(it, time.Now().UTC().Format(time.RFC3339))
		return w.s.Save(w.sessionPath)
	}
	a := &attempt{run: w, item: it}
	if err := yield(a); err != nil {
		return err
	}
	if !a.recorded {
		return fmt.Errorf("item %s: no attempt was recorded", it.Key)
	}
	return nil
}
