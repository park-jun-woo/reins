//ff:func feature=cli type=helper control=sequence level=error
//ff:what actComplete — 턴 registry의 `생성`.`complete` 액션(L0 생성자). CtxSystem/CtxPrompt로 rt.generator(아이템)이 고른 백엔드(Log 파생 승격 반영)의 Complete를 호출해 산출물을 CtxSubmission에 싣는다. 백엔드 에러는 *GenerateError로 래핑해 반환 — 틱 드라이버가 errors.As로 잡아 기록하되 try 불소비 + 연속 실패 차단으로 처리한다(결정 2). `자동 구동` 노드의 `한 번만` 가드가 틱 재실행에서 중복 생성을 막는다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// actComplete is the turn registry's `생성`.`complete` action (the L0 generator): it calls
// backend.Complete with CtxSystem/CtxPrompt and stores the output under CtxSubmission. A
// backend error is wrapped as *GenerateError so the tick driver catches it via errors.As
// and applies "record but consume no try + break on consecutive failures" (decision 2). The
// `자동 구동` node's once guard prevents duplicate generation on tick re-runs.
func (rt *turnRuntime) actComplete() tangeul.ActionFunc {
	return func(ctx toulmin.Context) error {
		system, _ := strOf(ctx, ctxSystem)
		prompt, _ := strOf(ctx, ctxPrompt)
		out, err := rt.generator(itemOf(ctx)).Complete(system, prompt)
		if err != nil {
			return &GenerateError{Err: err}
		}
		ctx.Set(ctxSubmission, out)
		return nil
	}
}
