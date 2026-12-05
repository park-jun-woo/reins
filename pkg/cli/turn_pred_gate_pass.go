//ff:func feature=cli type=helper control=sequence
//ff:what predGatePass — 턴 registry의 `게이트`.`제출 통과` 술어(§2 Prepare 합성 판정). CtxVerdict가 이미 있으면 그걸로 (Outcome==PASS) 판독(턴당 정확히 1회 평가·이중평가 금지). 없으면 rt.gateVerdict로 Prepare→short/Evaluator/Rules 판정을 계산해 CtxVerdict에 메모이즈하고 (PASS 여부, verdict) 반환. Prepare 에러는 CtxGateErr에 실어 (-1, err)로 표면화 — 드라이버가 판정 불발로 승격/계수한다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// predGatePass is the turn registry's `게이트`.`제출 통과` predicate (§2's Prepare-
// synthesizing judgment). When CtxVerdict is already set it reads (Outcome == PASS) from it
// (exactly one evaluation per turn, no double evaluation). Otherwise it computes the verdict
// via rt.gateVerdict (Prepare → short/Evaluator/Rules), memoizes it under CtxVerdict, and
// returns (isPASS, verdict). A Prepare error is stored under CtxGateErr and surfaced as
// (-1, err) so the driver promotes/counts it as a judgment miss.
func (rt *turnRuntime) predGatePass() tangeul.Pred {
	return tangeul.Pred{
		Fn: func(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
			if v, ok := ctx.Get(tangeul.CtxVerdict); ok {
				if v.(quest.Verdict).Outcome == quest.OutPass {
					return 1.0, v
				}
				return -1.0, v
			}
			v, err := rt.gateVerdict(ctx)
			if err != nil {
				ctx.Set(ctxGateErr, err)
				return -1.0, err
			}
			ctx.Set(tangeul.CtxVerdict, v)
			if v.Outcome == quest.OutPass {
				return 1.0, v
			}
			return -1.0, v
		},
	}
}
