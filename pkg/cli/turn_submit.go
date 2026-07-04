//ff:func feature=cli type=helper control=sequence level=error
//ff:what runTurnSubmit — 업무 `제출`. 세션 Find→TODO 확인→ctx{아이템, 제출물, CtxNow}로 doc.Run("제출", ctx)→판정·잠금·기록. Run 후 기록 불변식(recordInvariant)을 대조하고, CtxVerdict가 있으면 렌더, 없으면 게이트 evidence의 error를 명령 에러로 승격(없으면 판정 불발 에러) — Prepare 에러의 명령 에러 계약 보존.

package cli

import (
	"fmt"
	"io"
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// runTurnSubmit runs the `제출` endpoint: Find the item, confirm TODO, build
// ctx{item, submission, CtxNow}, and Run "제출" (judge → lock → record). After the Run it
// checks the record invariant; when CtxVerdict is present it renders, otherwise it promotes
// the gate evidence error to a command error (or a judgment-miss error) — preserving the
// Prepare-error command-error contract.
func runTurnSubmit(rt *turnRuntime, key string, raw []byte, out io.Writer) error {
	it, err := rt.s.Find(key)
	if err != nil {
		return err
	}
	if it.State != quest.TODO {
		return fmt.Errorf("item %s is %s, not TODO", key, it.State)
	}
	ctx := newTurnCtx(it, time.Now().UTC().Format(time.RFC3339), false)
	ctx.Set(ctxSubmission, string(raw))
	if err := rt.doc.Run("제출", ctx); err != nil {
		return err
	}
	if err := recordInvariant(ctx); err != nil {
		return err
	}
	v, ok := verdictOf(ctx)
	if !ok {
		return submitNoVerdict(ctx, key)
	}
	renderVerdict(out, key, it, v)
	return nil
}
