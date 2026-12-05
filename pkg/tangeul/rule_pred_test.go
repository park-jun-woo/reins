//ff:func feature=tangeul type=helper control=sequence
//ff:what TestRulePred — gate.Rule→Pred 어댑터 전 분기 고정: ID/Needs 승계, CtxGate 미주입·비-gate.Context·비발동은 (false,nil), 발동은 (true, toulmin.Fact 관례 evidence).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestRulePred: the adapter carries Meta.ID and needs; a missing CtxGate, a
// non-gate.Context, and a no-fire each return (false, nil); a fire returns
// (true, toulmin.Fact) copied from the rule's Fact.
func TestRulePred(t *testing.T) {
	r := gate.Rule{
		Meta: gate.RuleMeta{ID: "r1"},
		Check: func(ctx gate.Context) (bool, quest.Fact) {
			fire, _ := ctx.Submission.(bool)
			if !fire {
				return false, quest.Fact{}
			}
			return true, quest.Fact{Where: "w", Expected: "e", Actual: "a"}
		},
	}
	p := RulePred(r, "source-body")
	if p.ID != "r1" || len(p.Needs) != 1 || p.Needs[0] != "source-body" {
		t.Fatalf("pred meta = (%q, %v), want (r1, [source-body])", p.ID, p.Needs)
	}
	if ok, ev := p.Fn(toulmin.NewContext(), nil); ok != -1.0 || ev != nil {
		t.Fatalf("missing CtxGate: (%v, %v), want (false, nil)", ok, ev)
	}
	bad := toulmin.NewContext()
	bad.Set(CtxGate, 42)
	if ok, ev := p.Fn(bad, nil); ok != -1.0 || ev != nil {
		t.Fatalf("non-gate.Context: (%v, %v), want (false, nil)", ok, ev)
	}
	quiet := toulmin.NewContext()
	quiet.Set(CtxGate, gate.Context{Submission: false})
	if ok, ev := p.Fn(quiet, nil); ok != -1.0 || ev != nil {
		t.Fatalf("no-fire: (%v, %v), want (false, nil)", ok, ev)
	}
	loud := toulmin.NewContext()
	loud.Set(CtxGate, gate.Context{Submission: true})
	ok, ev := p.Fn(loud, nil)
	if ok != 1.0 || ev != (toulmin.Fact{Where: "w", Expected: "e", Actual: "a"}) {
		t.Fatalf("fire: (%v, %+v), want (true, fact w/e/a)", ok, ev)
	}
}
