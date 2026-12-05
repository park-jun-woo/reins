//ff:func feature=cli type=helper control=sequence level=error
//ff:what questComplete — `퀘스트 완료` 케이스가 활성인지(= 모든 아이템 terminal) 판독한다. EvaluateCase(순수, 부수효과 없음) + CaseActive로 종료 조건을 합성한다. allTerminal 술어가 세션을 직접 읽으므로 빈 ctx로 충분. 틱 루프의 `까지` 종료 판정에 쓴다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// questComplete reports whether the 퀘스트 완료 case is active (all items terminal),
// composing the termination condition from EvaluateCase (pure, no side effects) + CaseActive.
// The allTerminal predicate reads the session directly, so an empty ctx suffices. The tick
// loop uses this for its `까지` termination check.
func (rt *turnRuntime) questComplete() (bool, error) {
	results, err := rt.doc.EvaluateCase("퀘스트 완료", toulmin.NewContext())
	if err != nil {
		return false, err
	}
	return tangeul.CaseActive(results), nil
}
