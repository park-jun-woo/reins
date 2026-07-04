//ff:func feature=cli type=helper control=selection level=error
//ff:what noteEscalation — 승격 전이 턴에 "↑ escalating" 안내를 1회 출력한다(Phase003 §4 Log 파생 전이). opts.Escalate가 없으면 무동작. escalatedTransition(직전 턴 시점 파생값 false → 이번 Log에서 true)일 때만 발화하므로 결정론적·재시작 무중복이다. runTurnTick이 캐스케이드 시작 전 호출해 이번 턴 verdict보다 앞에 안내가 실린다.

package cli

import (
	"fmt"
	"io"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// noteEscalation prints the "↑ escalating" notice once on the escalation transition
// (Phase003 §4's Log-derived transition). It is a no-op when opts.Escalate is unset. It
// fires only when escalatedTransition holds (the prior turn's derived value was false yet
// this Log makes it true), so it is deterministic and free of restart duplicates.
// runTurnTick calls it before the cascade so the notice precedes this turn's verdict.
func (rt *turnRuntime) noteEscalation(it *quest.Item, out io.Writer) {
	if rt.opts == nil || rt.opts.Escalate == nil {
		return
	}
	if escalatedTransition(it, escalateRootCauses(rt.opts.EscalateOn)) {
		fmt.Fprintf(out, "  ↑ escalating %s to stronger model\n", it.Key)
	}
}
