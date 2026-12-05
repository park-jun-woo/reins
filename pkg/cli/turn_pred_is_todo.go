//ff:func feature=cli type=helper control=sequence
//ff:what predIsTodo — 턴 registry의 `래칫`.`isTodo` 술어. ctx의 아이템이 TODO 상태이면 활성(할 일). 아이템 미주입·타입 불일치는 비활성(-1, nil) — 캐스케이드가 진행하지 않는다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// predIsTodo is the turn registry's `래칫`.`isTodo` predicate: active (할 일) when the
// ctx item is in TODO. A missing or mistyped item no-fires (-1, nil).
func predIsTodo() tangeul.Pred {
	return tangeul.Pred{
		Fn: func(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
			v, ok := ctx.Get(ctxItem)
			if !ok {
				return -1.0, nil
			}
			it, ok := v.(*quest.Item)
			if !ok {
				return -1.0, nil
			}
			if it.State == quest.TODO {
				return 1.0, nil
			}
			return -1.0, nil
		},
	}
}
