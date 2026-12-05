//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what renderWalkthrough — 잔존 노드·superseded 이벤트로 에이전트 직통 "공략집"을 만든다(pkg/graph.renderWalkthrough와 같은 서사 구조): ① 결정타(잔존 활성 최상류 Fail)와 그 결정론 Fact, ② 결정타 외 잔존 전부를 "+곁가지(잔존)", ③ superseded된 활성 노드는 "X에 의해 superseded → 곁가지" 한 줄, ④ "뒤집으려면 결정타를 해소하라". 문자열 서식은 backend 재량(동등성 테이블은 Feedback 비교 안 함) — 자기 자신과의 결정론만 요구.

package tangeul

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// renderWalkthrough builds the agent-facing strategy text from the remaining nodes and
// the superseded events (the same narrative structure as pkg/graph.renderWalkthrough):
// (1) the root cause (the uppermost remaining active Fail) with its deterministic Fact,
// (2) every other remaining node as a "+ side-branch (remaining)" line, (3) each
// superseded active node as a one-line "superseded by X → side-branch", and (4) a "to
// flip the verdict, clear <root>" next action. String formatting is the backend's
// discretion (the equivalence table does not compare Feedback) — only self-determinism
// is required.
func renderWalkthrough(rt *caseRT, outcome quest.Outcome, root remainingEntry, siblings []remainingEntry, idx map[string]toulmin.TraceEntry) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s. root cause = %s (remaining active %s, upstream).\n",
		outcome, root.bind.ID, levelName(root.entry.Level))
	rf := factOf(root)
	fmt.Fprintf(&b, "  Fact: where=%s expected=%q actual=%q\n", rf.Where, rf.Expected, rf.Actual)
	for _, sib := range siblings {
		sf := factOf(sib)
		fmt.Fprintf(&b, "  + %s: remaining side-branch (where=%s expected=%q actual=%q).\n",
			sib.bind.ID, sf.Where, sf.Expected, sf.Actual)
	}
	for _, ev := range collectSupersededEvents(rt, idx) {
		fmt.Fprintf(&b, "  %s: superseded by %s → side-branch.\n", ev.absorbed, ev.by)
	}
	fmt.Fprintf(&b, "  → to flip the verdict, clear %s.\n", root.bind.ID)
	return b.String()
}
