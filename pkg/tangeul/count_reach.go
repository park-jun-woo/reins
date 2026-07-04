//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what countReach — 배제 순방향 그래프(superseder→[superseded])에서 start가 직·간접으로 흡수하는 하류 노드 수를 센다(반복 스택 순회). 상류일수록 reach가 크다 → RootCause(위상 최상류) 선택의 순위 키. 자기 자신은 제외(start의 하류부터 방문), 재방문은 visited로 차단(사이클 안전, pkg/graph.supersedesReach 대응).

package tangeul

// countReach counts how many downstream nodes start absorbs, directly or transitively,
// in the exclusion forward graph (superseder → [superseded]), via an iterative stack
// walk. A more upstream node has a larger reach — the ranking key for selecting the
// root cause (topologically uppermost). The node itself is excluded (traversal begins
// from start's downstream), and re-visits are guarded by the visited set (cycle-safe,
// the counterpart of pkg/graph.supersedesReach).
func countReach(fwd map[string][]string, start string) int {
	visited := make(map[string]bool)
	stack := append([]string(nil), fwd[start]...)
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[cur] {
			continue
		}
		visited[cur] = true
		stack = append(stack, fwd[cur]...)
	}
	return len(visited)
}
