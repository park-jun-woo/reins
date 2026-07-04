//ff:func feature=cli type=helper control=sequence
//ff:what predIsTodo — 턴 registry의 `래칫`.`isTodo` 술어. ctx의 아이템이 TODO 상태이면 활성(할 일). 아이템 미주입·타입 불일치는 비활성(false, nil) — 캐스케이드가 진행하지 않는다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/pkg/toulmin"
)

// predIsTodo is the turn registry's `래칫`.`isTodo` predicate: active (할 일) when the
// ctx item is in TODO. A missing or mistyped item no-fires (false, nil).
func predIsTodo() tangeul.Pred {
	return tangeul.Pred{
		Fn: func(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
			v, ok := ctx.Get(ctxItem)
			if !ok {
				return false, nil
			}
			it, ok := v.(*quest.Item)
			if !ok {
				return false, nil
			}
			return it.State == quest.TODO, nil
		},
	}
}
