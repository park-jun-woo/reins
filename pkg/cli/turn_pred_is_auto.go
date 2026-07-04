//ff:func feature=cli type=helper control=sequence
//ff:what predIsAuto — 턴 registry의 `구동`.`isAuto` 술어(결정 5). ctx의 CtxAuto가 true이면 활성(자동 구동 → 생성·판정 진행). 미설정=수동이라 next/submit 진입점에서는 비활성이고, 오직 내부 틱 드라이버만 이 플래그를 세운다 — 수동/자동 차이가 코드 분기가 아니라 이 규칙 하나로 환원된다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/pkg/toulmin"
)

// predIsAuto is the turn registry's `구동`.`isAuto` predicate (decision 5): active (자동
// 구동 → generate and judge) when ctx's CtxAuto is true. Unset means manual, so it is
// inactive at the next/submit entry points and only the internal tick driver sets the
// flag — the manual/automatic difference reduces to this one rule, not a code branch.
func predIsAuto() tangeul.Pred {
	return tangeul.Pred{
		Fn: func(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
			v, ok := ctx.Get(ctxAuto)
			if !ok {
				return false, nil
			}
			b, ok := v.(bool)
			return ok && b, nil
		},
	}
}
