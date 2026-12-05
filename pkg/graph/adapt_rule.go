//ff:func feature=graph type=helper control=sequence
//ff:what adaptRule — gate.Rule.Check(gate.Context)(bool, quest.Fact)를 toulmin func(Context, Specs)(float64, any)로 감싼다. toulmin ctx에서 gctxKey로 reins gate.Context를 꺼내 Check를 돌리고, 발동 시 (1, fact)를 — fact의 Rule ID를 ruleID로 스탬프해 — evidence로 반환한다. ctx 미주입 시 비발동.

package graph

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// adaptRule wraps a gate.Rule's Check into a toulmin rule function. It retrieves
// the reins gate.Context from the toulmin context under gctxKey, runs Check, and
// on fire returns (1, fact) with fact.Rule stamped to ruleID as evidence. Each
// call to adaptRule returns a distinct closure (distinct fn value); uniqueness of
// the toulmin ruleID is guaranteed by the idSpec attached at registration.
func adaptRule(r gate.Rule, ruleID string) func(toulmin.Context, toulmin.Specs) (float64, any) {
	return func(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
		gv, ok := ctx.Get(gctxKey)
		if !ok {
			return -1.0, nil
		}
		gctx, ok := gv.(gate.Context)
		if !ok {
			return -1.0, nil
		}
		fired, fact := r.Check(gctx)
		if !fired {
			return -1.0, nil
		}
		fact.Rule = ruleID
		return 1.0, fact
	}
}
