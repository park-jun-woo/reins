//ff:func feature=cli type=helper control=sequence
//ff:what workflowAdvance — rejects unrecorded turns.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/quest"
)

func (w *workflow) advance(it *quest.Item, yield func(any) error) error {
	a := newAttempt(w, it)
	if err := yield(a); err != nil {
		return err
	}
	if !a.recorded {
		return fmt.Errorf("item %s: no attempt was recorded", it.Key)
	}
	return nil
}
