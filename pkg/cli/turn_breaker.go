//ff:func feature=cli type=helper control=selection level=error
//ff:what breakerCount — 루프 차단기의 연속 카운터 증가·판정. 생성 실패와 판정 불발을 같은 카운터로 계수하고(사유는 reason으로 구분 보고), maxGenFailsOf(opts)에 이르면 loop 에러를 반환한다 — 아이템은 TODO로 남는다(운영 장애이지 아이템 잘못이 아님). cause가 있으면 %w로 원문 백엔드 에러를 감싼다.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// breakerCount bumps and tests the circuit breaker's consecutive counter. Generation
// failures and judgment misses share one counter (reason distinguishes them in the report);
// reaching maxGenFailsOf(opts) returns a loop error, leaving the item TODO (an operational
// outage, not the item's fault). A non-nil cause is wrapped with %w.
func (rt *turnRuntime) breakerCount(it *quest.Item, reason string, cause error, consec *int) error {
	*consec++
	if *consec < maxGenFailsOf(rt.opts) {
		return nil
	}
	if cause != nil {
		return fmt.Errorf("item %s: %d consecutive %s(es) — aborting loop as an operational outage (item left TODO): %w", it.Key, *consec, reason, cause)
	}
	return fmt.Errorf("item %s: %d consecutive %s(es) — aborting loop as an operational outage (item left TODO)", it.Key, *consec, reason)
}
