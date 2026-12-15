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
	a, err := toulmin.Arg[*attempt](ctx, b, "turn")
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
	return w.breakerCount(a.item, "generation failure", a.generationErr, &w.outages)
}
