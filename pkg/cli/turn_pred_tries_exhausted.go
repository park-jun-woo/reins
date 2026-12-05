//ff:func feature=cli type=helper control=sequence
//ff:what predTriesExhausted — 턴 registry의 `래칫`.`triesExhausted` 반박 술어. ctx 아이템의 Tries가 기준값 이상이면 활성(시도 소진 → 할 일 무효 → lockDone). 기준값은 specs의 ConstSpec `최대 시도`(문서 정의)에서 읽고, 없으면 quest.MaxTries로 폴백 — rt.maxTries()와 같은 문서 값을 봐 기준의 SSOT가 하나다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// predTriesExhausted is the turn registry's `래칫`.`triesExhausted` counter predicate:
// active when the ctx item's Tries reaches the threshold (시도 소진 → 할 일 defeated →
// lockDone). The threshold comes from the ConstSpec `최대 시도` in specs (the document
// definition), falling back to quest.MaxTries — the same document value rt.maxTries()
// reads, so the threshold has one source of truth.
func predTriesExhausted() tangeul.Pred {
	return tangeul.Pred{
		Fn: func(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
			v, ok := ctx.Get(ctxItem)
			if !ok {
				return -1.0, nil
			}
			it, ok := v.(*quest.Item)
			if !ok {
				return -1.0, nil
			}
			if it.Tries >= triesThreshold(specs) {
				return 1.0, nil
			}
			return -1.0, nil
		},
	}
}
