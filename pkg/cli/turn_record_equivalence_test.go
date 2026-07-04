//ff:func feature=cli type=command control=iteration dimension=1 level=error
//ff:what TestTurnRecordEquivalence — 기록 동등성 골든. 다섯 Outcome 전부에 대해 turn 경로(runTurnSubmit → lockPass→recordAttempt)가 만든 최종 Item이 quest.Apply 단독 경로와 JSON 바이트 동일함을 checkRecordEquiv로 대조한다. now는 turn 경로가 스탬프한 CollectedAt를 재사용해 시각 차이를 제거하고, PASS의 lockPass 재잠금이 ApplyN과 멱등임을 함께 검증한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnRecordEquivalence pins the record-equivalence golden across all five outcomes,
// delegating each comparison to checkRecordEquiv.
func TestTurnRecordEquivalence(t *testing.T) {
	outcomes := []quest.Outcome{quest.OutPass, quest.OutReview, quest.OutFail, quest.OutSkip, quest.OutBlock}
	for _, o := range outcomes {
		checkRecordEquiv(t, o)
	}
}
