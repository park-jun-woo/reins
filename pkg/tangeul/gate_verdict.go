//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what GateVerdict — gate.md 케이스 하나를 staged로 판정한다(pkg/graph.EvaluateStaged 재현, tier 분류 기준만 Pred.Needs). ① tier-0 서브케이스(캐시)를 evalWithGate로 평가→caseVerdict, 잔존 Fail이면 즉시 반환(provider 0회, 네트워크 0). ② clean이면 resolveGrounds로 tier-1 ground를 provider+snap으로 1회씩 resolve해 gctx.Grounds 주입(resolve 에러는 terminal FAIL). ③ 전체 케이스를 evalWithGate로 평가→caseVerdict. 엔진 오류는 engineErrVerdict로 FAIL 환원. error 반환은 케이스 미존재(호출 계약 위반)에 한정 — 판정 가능한 실패는 전부 Verdict로 환원한다.

package tangeul

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// GateVerdict judges one gate.md case in staged form (reproducing
// pkg/graph.EvaluateStaged, with tier membership coming from Pred.Needs). (1) It
// evaluates the cached tier-0 sub-case via evalWithGate → caseVerdict; a residual Fail
// returns immediately (zero provider calls, zero network). (2) When clean, resolveGrounds
// resolves each tier-1 ground once via provider+snap and injects them into gctx.Grounds
// (a resolve error is a terminal FAIL). (3) It evaluates the full case via evalWithGate →
// caseVerdict. An engine error reduces to a FAIL via engineErrVerdict. The error return
// is limited to a missing case (a call-contract violation) — every judgeable failure is
// reduced to a Verdict.
func (d *Doc) GateVerdict(caseName string, gctx gate.Context, snap *ground.Snapshot, provider GroundProvider) (quest.Verdict, error) {
	rt, ok := d.cases[caseName]
	if !ok {
		return quest.Verdict{}, fmt.Errorf("tangeul: unknown case %q", caseName)
	}
	results0, err := evalWithGate(rt.tier0, gctx)
	if err != nil {
		return engineErrVerdict(err), nil
	}
	v0 := d.caseVerdict(rt.tier0, results0)
	if v0.Outcome == quest.OutFail {
		return v0, nil
	}
	grounds, failV := resolveGrounds(rt, gctx, snap, provider)
	if failV != nil {
		return *failV, nil
	}
	gctx.Grounds = grounds
	results, err := evalWithGate(rt, gctx)
	if err != nil {
		return engineErrVerdict(err), nil
	}
	return d.caseVerdict(rt, results), nil
}
