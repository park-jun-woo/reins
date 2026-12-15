//ff:func feature=cli type=helper control=sequence
//ff:what Record — records exactly one judged attempt and exports terminal results.

package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Record records exactly one judged attempt and exports terminal results.
func Record(ctx toulmin.Context, b toulmin.Backing) error {
	a, err := toulmin.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}

	if a.recorded || a.item.State != quest.TODO || a.verdict == nil {
		return fmt.Errorf("item %s: expected a pending, judged attempt", a.item.Key)
	}
	w := a.run
	if err = applyVerdictAt(w.s, a.item, *a.verdict, time.Now().UTC().Format(time.RFC3339), quest.MaxTries, w.outPath, w.sessionPath); err != nil {
		return err
	}
	a.recorded = true
	w.outages = 0
	renderVerdict(os.Stdout, a.item.Key, a.item, *a.verdict)
	return nil
}
