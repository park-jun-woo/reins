//ff:func feature=tangeul type=helper control=sequence
//ff:what RulePred — 기존 gate.Rule.Check를 tangeul 술어(Pred)로 감싸는 어댑터(pkg/graph.adaptRule 대응). Pred.ID는 rule.Meta.ID(RootCause/Fact.Rule/RuleSystem 키 연속성), Needs는 ground 의존 선언(문서 표면이 아니라 바인딩 계층 책임 — 열린결정 7 단기안 b). Fn은 toulmin ctx에서 CtxGate로 gate.Context를 꺼내 Check를 돌리고, 발동 시 (true, toulmin.Fact 관례 타입) 반환, ctx 미주입·비-gate.Context·비발동은 (false, nil).

package tangeul

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/toulmin/pkg/toulmin"
)

// RulePred adapts an existing gate.Rule's Check into a tangeul predicate (the
// counterpart of pkg/graph.adaptRule). Pred.ID is rule.Meta.ID (continuity of the
// RootCause/Fact.Rule/RuleSystem keys); Needs declares the ground dependency at the
// binding layer rather than the document surface (open decision 7, short answer (b)).
// The Fn reads the gate.Context from the toulmin ctx under CtxGate, runs Check, and on
// fire returns (true, toulmin.Fact) as evidence; a missing ctx, a non-gate.Context, or
// a no-fire returns (false, nil).
func RulePred(r gate.Rule, needs ...string) Pred {
	return Pred{
		ID:    r.Meta.ID,
		Needs: needs,
		Fn: func(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
			gv, ok := ctx.Get(CtxGate)
			if !ok {
				return false, nil
			}
			gctx, ok := gv.(gate.Context)
			if !ok {
				return false, nil
			}
			fired, fact := r.Check(gctx)
			if !fired {
				return false, nil
			}
			return true, toulmin.Fact{Where: fact.Where, Expected: fact.Expected, Actual: fact.Actual}
		},
	}
}
