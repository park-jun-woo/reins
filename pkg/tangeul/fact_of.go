//ff:func feature=tangeul type=helper control=sequence
//ff:what factOf — 잔존 노드의 TraceEntry.Evidence를 quest.Fact로 옮긴다. Evidence가 toulmin.Fact 관례 타입이면 Where/Expected/Actual을 sprintOr로 결정론적 문자열화(nil→"")하고, 아니면 zero Fact(빈 문자열). Fact.Rule에는 노드 한글 이름이 아니라 바인딩 Pred.ID를 찍는다 — 현행 comail 규칙 ID가 RootCause/Fact.Rule에 그대로 유지돼 rule-ID 키 소비자가 무수정으로 산다(동등성의 핵심).

package tangeul

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// factOf moves a remaining node's TraceEntry.Evidence into a quest.Fact. If the
// Evidence is the toulmin.Fact convention type, its Where/Expected/Actual are
// deterministically stringified via sprintOr (nil→""); otherwise the fields stay empty
// (a zero Fact). Fact.Rule carries the binding's Pred.ID, not the node's Korean name —
// so the current comail rule IDs stay on RootCause/Fact.Rule and rule-ID key consumers
// survive unchanged (the crux of the equivalence).
func factOf(re remainingEntry) quest.Fact {
	f, _ := re.entry.Evidence.(toulmin.Fact)
	return quest.Fact{
		Rule:     re.bind.ID,
		Where:    sprintOr(f.Where),
		Expected: sprintOr(f.Expected),
		Actual:   sprintOr(f.Actual),
	}
}
