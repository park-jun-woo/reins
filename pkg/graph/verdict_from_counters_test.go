//ff:func feature=graph type=helper control=iteration dimension=1
//ff:what TestVerdictFromCountersBranches — verdictFromCounters를 직접 호출해 스위치 전 분기 고정: anyFail→FAIL(+Facts, Review 동시라도 FAIL 우선), anyReview만→REVIEW(+Facts), 둘 다 거짓→PASS(Facts 없음).

package graph

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestVerdictFromCountersBranches: every switch arm of verdictFromCounters invoked
// directly — anyFail yields FAIL with Facts (and dominates anyReview), anyReview
// alone yields REVIEW with Facts, neither yields PASS without Facts.
func TestVerdictFromCountersBranches(t *testing.T) {
	facts := []quest.Fact{{Where: "x"}}

	cases := []struct {
		name        string
		anyFail     bool
		anyReview   bool
		wantOutcome quest.Outcome
		wantFacts   bool
	}{
		{"fail", true, false, quest.OutFail, true},
		{"fail dominates review", true, true, quest.OutFail, true},
		{"review", false, true, quest.OutReview, true},
		{"pass", false, false, quest.OutPass, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := verdictFromCounters(c.anyFail, c.anyReview, facts)
			if v.Outcome != c.wantOutcome {
				t.Fatalf("outcome = %q, want %q", v.Outcome, c.wantOutcome)
			}
			if got := len(v.Facts) > 0; got != c.wantFacts {
				t.Fatalf("hasFacts = %v, want %v", got, c.wantFacts)
			}
		})
	}
}
