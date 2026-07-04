//ff:func feature=cli type=helper control=selection
//ff:what generator — 이 턴의 L0 백엔드를 Log 파생으로 고른다(결정 3). opts.Escalate가 있고 아이템 Log에 EscalateOn RootCause가 하나라도 있으면(escalatedFromLog) 강한 백엔드, 아니면 기본 backend. 영속 래치 없이 매 턴 Log에서 파생하므로 재시작 내성이 공짜다 — 같은 바이너리+같은 Log → 같은 선택. actComplete가 생성 직전 호출한다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// generator picks this turn's L0 backend by deriving from the Log (decision 3): the
// stronger opts.Escalate backend when it is set and any prior Attempt in the item's Log
// carries an EscalateOn RootCause (escalatedFromLog), otherwise the primary backend. No
// persistent latch — derived each turn from the Log — so restart tolerance is free and the
// same binary + same Log always selects the same backend. actComplete calls it just before
// generating.
func (rt *turnRuntime) generator(it *quest.Item) llm.Backend {
	if rt.opts != nil && rt.opts.Escalate != nil && it != nil &&
		escalatedFromLog(it, escalateRootCauses(rt.opts.EscalateOn)) {
		return rt.opts.Escalate
	}
	return rt.backend
}
