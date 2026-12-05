//ff:func feature=cli type=helper control=sequence level=error
//ff:what actLockDone — 턴 registry의 `래칫`.`lockDone` 액션(방어적 DONE 잠금). CtxNow로 quest.LockDone(it, now)(합성 FAIL verdict 스탬프)을 실행하고 세션을 Save한다. `시도 소진`이 활성(Tries≥최대 시도인데 TODO)인 구세션·수동 편집 아이템을 결정론적으로 회수한다 — 정상 운영에선 recordAttempt가 이미 DONE 잠금이라 도달 불가.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// actLockDone is the turn registry's `래칫`.`lockDone` action (the defensive DONE lock): it
// runs quest.LockDone(it, now) (stamping a synthetic FAIL verdict) from CtxNow and Saves the
// session. It deterministically reclaims a Tries≥최대 시도-yet-TODO item from an old session
// or manual edit — unreachable in normal operation, where recordAttempt already locked DONE.
func (rt *turnRuntime) actLockDone() tangeul.ActionFunc {
	return func(ctx toulmin.Context) error {
		quest.LockDone(itemOf(ctx), nowOf(ctx))
		return rt.s.Save(rt.sessionPath)
	}
}
