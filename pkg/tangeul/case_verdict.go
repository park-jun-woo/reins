//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what caseVerdict — 케이스 하나의 Evaluate 결과(results)를 quest.Verdict로 환원한다. collectRemaining으로 잔존 위반 노드를 문서 순서로 모으고, 각 노드의 Fact를 factOf로 회수하며 Level 플래그(Fail/Review)를 집계한다. verdictFromLevels로 Outcome을 정하고, PASS가 아니면 selectRootCause로 결정타를 골라 RootCause(bind.ID)를 찍고 renderWalkthrough로 Feedback을 채운다. 결정론: 같은 (rt, results) → 같은 Outcome/RootCause/Facts.

package tangeul

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// caseVerdict reduces one case's Evaluate results to a quest.Verdict. It collects the
// remaining violation nodes in document order via collectRemaining, recovers each
// node's Fact with factOf, and aggregates the Level flags (Fail/Review). It decides the
// Outcome with verdictFromLevels; when not PASS it picks the decisive blow with
// selectRootCause, stamps RootCause (bind.ID), and fills Feedback via renderWalkthrough.
// Deterministic: same (rt, results) → same Outcome/RootCause/Facts.
func (d *Doc) caseVerdict(rt *caseRT, results []toulmin.EvalResult) quest.Verdict {
	remaining := collectRemaining(rt, results)
	var facts []quest.Fact
	anyFail, anyReview := false, false
	for _, re := range remaining {
		facts = append(facts, factOf(re))
		switch re.entry.Level {
		case toulmin.Fail:
			anyFail = true
		case toulmin.Review:
			anyReview = true
		}
	}
	v := verdictFromLevels(anyFail, anyReview, facts)
	if v.Outcome != quest.OutPass {
		root, siblings := selectRootCause(rt, remaining)
		v.RootCause = root.bind.ID
		v.Feedback = renderWalkthrough(rt, v.Outcome, root, siblings, traceIndex(results))
	}
	return v
}
