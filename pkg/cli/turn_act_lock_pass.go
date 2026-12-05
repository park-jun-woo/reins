//ff:func feature=cli type=helper control=sequence
//ff:what actLockPass — 턴 registry의 `래칫`.`lockPass` 액션(유일한 PASS 잠금). CtxVerdict(PASS)와 CtxNow로 quest.LockPass(it, v, now)를 실행한다 — 게이트 통과 노드가 활성일 때만 발화하는 단일 간선. 영속화(Save·export)는 뒤이어 발화하는 recordAttempt가 맡고, 같은 now·verdict를 공유하므로 재잠금이 멱등이다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// actLockPass is the turn registry's `래칫`.`lockPass` action (the sole PASS lock): it runs
// quest.LockPass(it, v, now) from CtxVerdict (a PASS) and CtxNow — the single edge that only
// fires when the 게이트 통과 node is active. Persistence (Save/export) is the following
// recordAttempt's job, and sharing the same now/verdict makes the re-lock idempotent.
func (rt *turnRuntime) actLockPass() tangeul.ActionFunc {
	return func(ctx toulmin.Context) error {
		v, ok := verdictOf(ctx)
		if !ok {
			return nil
		}
		quest.LockPass(itemOf(ctx), v, nowOf(ctx))
		return nil
	}
}
