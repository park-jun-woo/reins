//ff:func feature=cli type=helper control=sequence
//ff:what newTurnCtx — 턴 1회분의 새 toulmin ctx를 만든다(틱 하나 = ctx 하나). 아이템·CtxNow를 싣고 auto면 CtxAuto=true를 세운다(내부 틱 드라이버만). 매 틱 백지에서 시작해 `한 번만` 가드가 한 캐스케이드 내부 중복만 막게 한다 — 턴 간 in-memory 상태 금지(조립 입력은 영속 Log뿐).

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// newTurnCtx builds a fresh toulmin ctx for one turn (one tick = one ctx), loading the item
// and CtxNow, and setting CtxAuto=true when auto (the internal tick driver only). Each tick
// starts from a blank slate so the once guards bound duplication within one cascade only —
// no in-memory state survives between turns (the compose input is the persistent Log alone).
func newTurnCtx(it *quest.Item, now string, auto bool) toulmin.Context {
	ctx := toulmin.NewContext()
	ctx.Set(ctxItem, it)
	ctx.Set(ctxNow, now)
	if auto {
		ctx.Set(ctxAuto, true)
	}
	return ctx
}
