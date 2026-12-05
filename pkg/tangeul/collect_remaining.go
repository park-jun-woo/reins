//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what collectRemaining — 케이스 평가 결과에서 잔존 위반 노드(반박/예외 롤 중 활성 && !Excluded)를 문서 선언 순서(= 바인딩 순서)로 모은다. traceIndex로 노드 Short→TraceEntry를 얻고, binds를 순회하며 위반 롤만 골라 그 trace 엔트리를 조회한다. binds가 노드별 유일하므로 다중 워런트 중복은 자연 dedup. 배제(Excluded)는 toulmin이 이미 계산해 실어 오므로 여기서 supersession을 다시 적용하지 않는다.

package tangeul

import (
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// collectRemaining gathers the remaining violation nodes (counter/except roles that
// are activated and not Excluded) from a case's evaluation results, in document
// declaration order (= binding order). It indexes node Short → TraceEntry via
// traceIndex, then walks binds keeping only violation roles and looking up their trace
// entry. Because binds are unique per node, the multi-warrant duplication dedups
// naturally. Exclusion arrives precomputed from toulmin (Excluded), so no supersession
// is re-applied here.
func collectRemaining(rt *caseRT, results []toulmin.EvalResult) []remainingEntry {
	idx := traceIndex(results)
	var out []remainingEntry
	for _, b := range rt.binds {
		if b.Role != ast.CounterRule && b.Role != ast.ExceptRule {
			continue
		}
		te, ok := idx[b.Short]
		if !ok || !te.Activated || te.Excluded {
			continue
		}
		out = append(out, remainingEntry{bind: b, entry: te})
	}
	return out
}
