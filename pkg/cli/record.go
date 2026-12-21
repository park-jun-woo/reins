//ff:func feature=cli type=helper control=sequence
//ff:what Record — records exactly one judged attempt and exports terminal results.

package cli

import (
	"fmt"
	"math"
	"os"
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Record records exactly one judged attempt and exports terminal results.
func Record(ctx toulmin.Context, b toulmin.Backing) error {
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
		// ApplyN is a shared persistence primitive. Only a failed attempt
		// consumes a try. The MD case determines whether it is the last one.
		limit := math.MaxInt
		if *final {
			limit = a.item.Tries + 1
		}
		err = applyVerdictAt(w.s, a.item, *a.verdict, time.Now().UTC().Format(time.RFC3339), limit, w.outPath, w.sessionPath)
	}
	if err != nil {
		return err
	}
	a.recorded = true
	w.outages = 0
	renderVerdict(os.Stdout, a.item.Key, a.item, *a.verdict)
	return nil
}
