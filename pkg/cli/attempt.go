//ff:type feature=cli type=model
//ff:what attempt — carries one fresh gate decision, never shared across retries.

package cli

import (
	"fmt"
	"github.com/park-jun-woo/tomun/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

type attempt struct {
	// TANGDOWN reads the prospective counters before the save operation.
	TryNumber, TryLimit         int
	FailureNumber, FailureLimit int

	run           *workflow
	item          *quest.Item
	approved      bool
	verdict       *quest.Verdict
	generationErr error
	recorded      bool
}

func newAttempt(w *workflow, it *quest.Item) *attempt {
	return &attempt{run: w, item: it, TryNumber: it.Tries + 1, TryLimit: quest.MaxTries,
		FailureNumber: w.outages + 1, FailureLimit: maxGenFailsOf(w.opts)}
}

// The shared workflow supplies the decision alongside the attempt. A direct
// caller passing the original attempt still gets the original default limits.
func recordDecision(ctx tangine.Context, b tangine.Backing) (*attempt, *bool, error) {
	v, err := tangine.Arg[any](ctx, b, "turn")
	if err != nil {
		return nil, nil, err
	}
	if a, ok := v.(*attempt); ok && a != nil {
		return a, nil, nil
	}
	m, _ := v.(map[string]any)
	a, _ := m["attempt"].(*attempt)
	final, ok := m["final"].(bool)
	if !ok || a == nil {
		return nil, nil, fmt.Errorf("expected an attempt and a final decision")
	}
	return a, &final, nil
}
