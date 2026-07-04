//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what supersedeReach — 케이스의 `배제한다` 간선(ast.Supersede)에서 노드명→배제 이행 폐포 도달수 맵을 로드 시 1회 전계산한다. 순방향 인접(superseder→[superseded])을 만든 뒤 각 superseder에 countReach를 돌린다. 간선 없는 노드는 맵에 없어 조회 시 기본 0 — selectRootCause의 순위 키. 같은 문서 → 같은 위상 → 결정론.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// supersedeReach precomputes, once at load, a node-name → transitive-exclusion-reach
// map from the case's `excludes` edges (ast.Supersede). It builds the forward adjacency
// (superseder → [superseded]) then runs countReach for each superseder. A node with no
// outgoing edge is absent from the map (lookups default to 0) — the ranking key for
// selectRootCause. Same document → same topology → deterministic.
func supersedeReach(edges []ast.Supersede) map[string]int {
	fwd := make(map[string][]string)
	for _, e := range edges {
		fwd[e.Superseder] = append(fwd[e.Superseder], e.Superseded)
	}
	reach := make(map[string]int, len(fwd))
	for node := range fwd {
		reach[node] = countReach(fwd, node)
	}
	return reach
}
