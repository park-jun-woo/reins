//ff:func feature=tangeul type=helper control=sequence
//ff:what GatePred — 게이트 문서의 entry 케이스 판정을 턴 그래프용 순수 술어로 감싼다(Phase001 §7 단기 해법 — 문서 간 합성을 registry 계층에서). 반환 판정값 = Outcome이 PASS면 1, 아니면 -1. verdict를 CtxVerdict에 메모이즈 — 어느 술어가 먼저 요구하든 게이트 평가는 턴당 정확히 1회(이중평가 금지). newSnap은 요청(턴)당 스냅샷 생성자. CtxGate 미주입·비-gate.Context는 RulePred와 같은 ok-체크판으로 비발동, 엔진 에러는 (-1, err)로 표면화.

package tangeul

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// GatePred wraps a gate document's entry-case judgment as a pure predicate for the turn
// graph (Phase001 §7's short answer — cross-document composition at the registry layer).
// The returned bool is (Outcome == PASS). It memoizes the verdict under CtxVerdict, so
// whichever predicate first demands it, the gate is evaluated exactly once per turn (no
// double evaluation). newSnap is the per-request (per-turn) snapshot constructor. A
// missing CtxGate or a non-gate.Context no-fires via the same ok-check board as RulePred;
// an engine error surfaces as (-1, err).
func GatePred(gd *Doc, entryCase string, newSnap func() *ground.Snapshot, provider GroundProvider) Pred {
	return Pred{
		ID: gd.Subject + "." + entryCase,
		Fn: func(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
			if v, ok := ctx.Get(CtxVerdict); ok {
				if v.(quest.Verdict).Outcome == quest.OutPass {
					return 1.0, v
				}
				return -1.0, v
			}
			gv, ok := ctx.Get(CtxGate)
			if !ok {
				return -1.0, nil
			}
			gctx, ok := gv.(gate.Context)
			if !ok {
				return -1.0, nil
			}
			v, err := gd.GateVerdict(entryCase, gctx, newSnap(), provider)
			if err != nil {
				return -1.0, err
			}
			ctx.Set(CtxVerdict, v)
			if v.Outcome == quest.OutPass {
				return 1.0, v
			}
			return -1.0, v
		},
	}
}
