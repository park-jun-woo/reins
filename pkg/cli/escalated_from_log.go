//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what escalatedFromLog — 이전 Attempt 중 EscalateOn에 속하는 RootCause가 하나라도 있으면 true. composeFromLog와 같은 "오직 Log" 원리로 승격 상태를 파생해, 영속 필드 없이 재시작 내성이 공짜다(결정 3). EscalateOn은 바이너리 설정이라 같은 바이너리+같은 Log → 같은 백엔드 선택.

package cli

import "github.com/park-jun-woo/reins/pkg/quest"

// escalatedFromLog derives the escalation latch from the Log alone (decision 3): true
// when any prior Attempt carries a RootCause in escalateOn. Same "only the Log" law as
// composeFromLog — no persistent field, so restart tolerance is free and the same
// binary + same Log always selects the same backend.
func escalatedFromLog(it *quest.Item, escalateOn map[string]bool) bool {
	for _, a := range it.Log {
		if escalateOn[a.RootCause] {
			return true
		}
	}
	return false
}
