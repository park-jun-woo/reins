//ff:func feature=tangeul type=helper control=selection
//ff:what verdictFromLevels — 잔존 위반 노드의 레벨 플래그를 Verdict로 환원한다. anyFail→FAIL(+Facts), 아니면 anyReview→REVIEW(+Facts), 아니면 PASS(Facts 없음). pkg/graph.verdictFromCounters와 동일 의미 — 가중치 아님, 잔존 Fail 1개가 곧 FAIL.

package tangeul

import "github.com/park-jun-woo/reins/pkg/quest"

// verdictFromLevels reduces the remaining violation nodes' level flags to a Verdict:
// any Fail ⇒ FAIL (with Facts), else any Review ⇒ REVIEW (with Facts), else PASS (no
// Facts). Same semantics as pkg/graph.verdictFromCounters — never a weight; a single
// remaining Fail is FAIL.
func verdictFromLevels(anyFail, anyReview bool, facts []quest.Fact) quest.Verdict {
	switch {
	case anyFail:
		return quest.Verdict{Outcome: quest.OutFail, Facts: facts}
	case anyReview:
		return quest.Verdict{Outcome: quest.OutReview, Facts: facts}
	default:
		return quest.Verdict{Outcome: quest.OutPass}
	}
}
