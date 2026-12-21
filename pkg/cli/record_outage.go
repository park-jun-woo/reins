//ff:func feature=cli type=helper control=sequence
//ff:what RecordOutage — persists a failed generation without charging a judged attempt.

package cli

import (
	"fmt"
	"os"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// RecordOutage persists a failed generation without charging a judged attempt.
func RecordOutage(ctx toulmin.Context, b toulmin.Backing) error {
	a, final, err := recordDecision(ctx, b)
	if err != nil {
		return err
	}

	if a.generationErr == nil || a.recorded {
		return fmt.Errorf("item %s: no pending generation error", a.item.Key)
	}
	w := a.run
	v := backendErrorVerdict(a.generationErr)
	if err = applyGenerateErrorAt(w.s, a.item, v, w.outPath, w.sessionPath); err != nil {
		return err
	}
	a.recorded = true
	renderVerdict(os.Stdout, a.item.Key, a.item, v)
	if final == nil {
		return w.breakerCount(a.item, "generation failure", a.generationErr, &w.outages)
	}
	w.outages++
	if *final {
		return fmt.Errorf("item %s: %d consecutive generation failure(es) — aborting loop as an operational outage (item left TODO): %w", a.item.Key, w.outages, a.generationErr)
	}
	return nil
}
