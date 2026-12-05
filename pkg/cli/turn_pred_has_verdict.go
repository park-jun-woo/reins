//ff:func feature=cli type=helper control=sequence
//ff:what predHasVerdict — 턴 registry의 `래칫`.`hasVerdict` 술어(결정 1). ctx에 CtxVerdict(게이트 통과 술어가 채운 판정 결과)가 존재하면 활성(판정 완료 → recordAttempt). "판정 결과가 존재한다"는 실제 술어라 게이트가 평가되지 않은 틱(next의 자연 정지)에서는 기록이 발화하지 않는다 — FAIL이어도 verdict가 있으면 활성이라 기록된다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// predHasVerdict is the turn registry's `래칫`.`hasVerdict` predicate (decision 1): active
// (판정 완료 → recordAttempt) when ctx carries CtxVerdict, the judgment result the gate
// predicate fills. It is a real predicate — "a judgment result exists" — so a tick that
// never evaluated the gate (next's natural stop) does not fire the record, while any
// verdict including FAIL activates it.
func predHasVerdict() tangeul.Pred {
	return tangeul.Pred{
		Fn: func(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
			_, ok := ctx.Get(tangeul.CtxVerdict)
			if ok {
				return 1.0, nil
			}
			return -1.0, nil
		},
	}
}
