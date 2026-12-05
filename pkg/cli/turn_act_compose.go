//ff:func feature=cli type=helper control=sequence level=error
//ff:what actCompose — 턴 registry의 `조립`.`composeFromLog` 액션. ctx 아이템으로 composeFromLog(def, opts, s, it)를 호출해 (system, prompt)를 오직 영속 Log에서 조립하고 CtxSystem/CtxPrompt에 싣는다. Render 에러는 그대로 전파. `할 일` 노드의 `한 번만` 가드가 틱 재실행에서 중복 조립을 막는다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// actCompose is the turn registry's `조립`.`composeFromLog` action: it assembles
// (system, prompt) from the persistent Log alone via composeFromLog(def, opts, s, it) and
// stores them under CtxSystem/CtxPrompt. A Render error propagates. The `할 일` node's
// once guard prevents duplicate composition on tick re-runs.
func (rt *turnRuntime) actCompose() tangeul.ActionFunc {
	return func(ctx toulmin.Context) error {
		system, prompt, err := composeFromLog(rt.def, rt.opts, rt.s, itemOf(ctx))
		if err != nil {
			return err
		}
		ctx.Set(ctxSystem, system)
		ctx.Set(ctxPrompt, prompt)
		return nil
	}
}
