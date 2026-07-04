//ff:func feature=cli type=helper control=sequence level=error
//ff:what runTurnNext — 업무 `다음`(읽기·비변이). 다음 TODO 아이템으로 ctx{아이템, CtxNow}를 만들어 doc.Run("다음", ctx)를 돌린다 — 자동 구동 비활성이라 조립 후 캐스케이드가 자연 정지하고, CtxPrompt를 출력한다. TODO가 없으면 그 사실만 알린다. 정상 세션에선 사실상 read-only(방어적 lockDone만 예외).

package cli

import (
	"fmt"
	"io"
	"time"
)

// runTurnNext runs the `다음` endpoint (read-only): it builds ctx{item, CtxNow} for the next
// TODO item and Runs "다음", which — with 자동 구동 inactive — naturally stops after
// composition, then prints CtxPrompt. It reports when no TODO item remains. In a normal
// session it is effectively read-only (only the defensive lockDone is an exception).
func runTurnNext(rt *turnRuntime, out io.Writer) error {
	it := rt.s.NextTODO()
	if it == nil {
		fmt.Fprintln(out, "no TODO items remaining")
		return nil
	}
	ctx := newTurnCtx(it, time.Now().UTC().Format(time.RFC3339), false)
	if err := rt.doc.Run("다음", ctx); err != nil {
		return err
	}
	if prompt, ok := strOf(ctx, ctxPrompt); ok {
		fmt.Fprintln(out, prompt)
	}
	return nil
}
