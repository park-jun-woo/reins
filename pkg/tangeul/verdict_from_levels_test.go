//ff:func feature=tangeul type=helper control=sequence
//ff:what TestVerdictFromLevels — 레벨 플래그→Verdict 3분기 고정: anyFail이면 FAIL(+Facts), 아니면 anyReview면 REVIEW(+Facts), 둘 다 아니면 PASS(Facts 없음).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestVerdictFromLevels: anyFail wins as FAIL (facts kept), else anyReview is
// REVIEW (facts kept), else PASS carries no facts.
func TestVerdictFromLevels(t *testing.T) {
	facts := []quest.Fact{{Rule: "r"}}
	if v := verdictFromLevels(true, true, facts); v.Outcome != quest.OutFail || len(v.Facts) != 1 {
		t.Fatalf("fail flag: verdict = %+v, want FAIL with facts", v)
	}
	if v := verdictFromLevels(false, true, facts); v.Outcome != quest.OutReview || len(v.Facts) != 1 {
		t.Fatalf("review flag: verdict = %+v, want REVIEW with facts", v)
	}
	if v := verdictFromLevels(false, false, nil); v.Outcome != quest.OutPass || v.Facts != nil {
		t.Fatalf("no flags: verdict = %+v, want bare PASS", v)
	}
}
