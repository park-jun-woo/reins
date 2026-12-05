//ff:func feature=tangeul type=helper control=sequence
//ff:what evalWithGate — 조립된 케이스(rt) 하나를 gate.Context를 실은 toulmin ctx로 Evaluate한다(순수, Trace 켬). 예약 키 CtxGate로 gctx를 ctx에 실어 RulePred/GatePred가 꺼내게 한다. GateVerdict의 tier-0·전체 평가 두 진입점이 공유하는 어댑터.

package tangeul

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// evalWithGate Evaluates one assembled case (rt) under a toulmin ctx carrying the
// gate.Context (pure, Trace on). It stores gctx under the reserved CtxGate key so
// RulePred/GatePred can read it back. It is the adapter shared by GateVerdict's two
// evaluation entry points (tier-0 and full).
func evalWithGate(rt *caseRT, gctx gate.Context) ([]toulmin.EvalResult, error) {
	tctx := toulmin.NewContext()
	tctx.Set(CtxGate, gctx)
	return rt.g.Evaluate(tctx, toulmin.EvalOption{Trace: true})
}
