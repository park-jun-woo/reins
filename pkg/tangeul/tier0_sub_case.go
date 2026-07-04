//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what tier0SubCase — 케이스의 tier-0 서브케이스를 조립한다(로드 시 1회, staged 평가 ①단계 캐시). tier-0 멤버십: 일반 롤(워런트)이거나 바인딩 Needs가 빈 노드(네트워크 의존 없음). nodeFn으로 각 노드의 Needs를 뽑아 keep 집합을 만들고, filterCase로 간선까지 걸러 assembleCase에 넘겨 별도 *toulmin.Graph를 조립한다. tier-1 노드와 그에 걸린 배제 간선은 제외되므로 tier-0 평가에서 관측되지 않는다(네트워크 0회로 잔존 Fail 단락). pkg/graph.subGraph 대응.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// tier0SubCase assembles the case's tier-0 sub-case (once at load, cached as stage ① of
// staged evaluation). Tier-0 membership: a general-role node (a warrant) or a node
// whose binding Needs is empty (no network dependency). It extracts each node's Needs
// via nodeFn to build the keep set, filters the edges too via filterCase, and hands the
// copy to assembleCase to build a separate *toulmin.Graph. Tier-1 nodes and the exclude
// edges touching them are dropped, so they are never observed in the tier-0 evaluation
// (a residual Fail short-circuits with zero network). The counterpart of
// pkg/graph.subGraph.
func tier0SubCase(a *ast.Document, c ast.Case, reg *Registry, cases map[string]*caseRT) *caseRT {
	keep := make(map[string]bool, len(c.Nodes))
	for _, n := range c.Nodes {
		_, _, needs := nodeFn(cases, n, reg)
		if n.Role == ast.GeneralRule || len(needs) == 0 {
			keep[n.Name] = true
		}
	}
	rt, _ := assembleCase(a, filterCase(c, keep), reg, cases)
	return rt
}
