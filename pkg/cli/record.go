//ff:func feature=cli type=helper control=sequence
//ff:what Record — records exactly one judged attempt and exports terminal results.

package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// Record records exactly one judged attempt and exports terminal results.
func Record(ctx tangine.Context, b tangine.Backing) error {
	a, final, err := recordDecision(ctx, b)
	if err != nil {
		return err
	}

	if a.recorded || a.item.State != quest.TODO || a.verdict == nil {
		return fmt.Errorf("item %s: expected a pending, judged attempt", a.item.Key)
	}
	w := a.run
	if final == nil {
		err = applyVerdict(w.s, a.item, *a.verdict, w.outPath, w.sessionPath)
	} else {
		quest.ApplyDecision(a.item, *a.verdict, time.Now().UTC().Format(time.RFC3339), *final)
		err = persistVerdict(w.s, w.outPath, w.sessionPath)
	}
	if err != nil {
		return err
	}
	a.recorded = true
	w.outages = 0
	renderVerdict(os.Stdout, a.item.Key, a.item, *a.verdict)
	return nil
}
