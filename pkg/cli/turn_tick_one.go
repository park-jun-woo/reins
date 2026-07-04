//ff:func feature=cli type=helper control=sequence level=error
//ff:what runTurnTick — 자동 틱 1회(턴 1회). 먼저 noteEscalation으로 승격 전이 안내를 낼 수 있고, ctx{아이템, CtxAuto, CtxNow}로 RunCase("턴 시작 가능")를 돌려 조립→생성→판정→기록 캐스케이드를 구동한다. RunCase 에러는 handleTickError로(생성 실패 분기·차단기), 성공 시 기록 불변식 대조 후 CtxVerdict가 있으면 렌더·연속 카운터 리셋, 없는데 제출물은 생성됐으면 판정 불발로 차단기 계수.

package cli

import (
	"io"
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// runTurnTick runs one auto tick (one turn): ctx{item, CtxAuto, CtxNow} drives
// RunCase("턴 시작 가능") through the compose→generate→judge→record cascade. A RunCase error
// goes to handleTickError (generation-failure branch + breaker); on success it checks the
// record invariant, then renders and resets the consecutive counter when CtxVerdict is
// present, or counts a judgment miss on the breaker when no verdict yet a submission was made.
func (rt *turnRuntime) runTurnTick(it *quest.Item, consec *int, out io.Writer) error {
	rt.noteEscalation(it, out)
	ctx := newTurnCtx(it, time.Now().UTC().Format(time.RFC3339), true)
	if err := rt.doc.RunCase("턴 시작 가능", ctx); err != nil {
		return rt.handleTickError(it, err, consec, out)
	}
	if err := recordInvariant(ctx); err != nil {
		return err
	}
	if v, ok := verdictOf(ctx); ok {
		*consec = 0
		renderVerdict(out, it.Key, it, v)
		return nil
	}
	if _, gen := strOf(ctx, ctxSubmission); gen {
		return rt.breakerCount(it, "judgment miss", nil, consec)
	}
	return nil
}
