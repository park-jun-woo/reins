//ff:func feature=cli type=helper control=sequence level=error
//ff:what actRecordAttempt — 턴 registry의 `래칫`.`recordAttempt` 액션(판정된 턴의 기록·결정 1). CtxVerdict·CtxNow·문서 정의 최대 시도(rt.maxTries())로 applyVerdictAt를 호출해 Attempt 적재+FAIL 래칫+비-PASS 잠금+Save+export를 수행하고, 발화 마크(CtxRecorded)를 세워 실행기의 기록 불변식 대조에 넘긴다. PASS 턴은 lockPass의 재잠금과 멱등이라 최종 Item이 quest.Apply 단독과 바이트 동일.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// actRecordAttempt is the turn registry's `래칫`.`recordAttempt` action (recording a judged
// turn, decision 1): it calls applyVerdictAt with CtxVerdict, CtxNow, and the document's
// `최대 시도` (rt.maxTries()) — loading the Attempt, ratcheting FAIL, locking non-PASS,
// Saving, and exporting — then sets CtxRecorded so the runner can check the record
// invariant. On a PASS turn it re-locks idempotently with lockPass, so the final Item is
// byte-identical to quest.Apply alone.
func (rt *turnRuntime) actRecordAttempt() tangeul.ActionFunc {
	return func(ctx toulmin.Context) error {
		v, ok := verdictOf(ctx)
		if !ok {
			return nil
		}
		if err := applyVerdictAt(rt.s, itemOf(ctx), v, nowOf(ctx), rt.maxTries(), rt.outPath, rt.sessionPath); err != nil {
			return err
		}
		ctx.Set(ctxRecorded, true)
		return nil
	}
}
