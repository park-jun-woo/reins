//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what filterCase — ast.Case에서 keep 집합의 노드만 남긴 사본을 만든다. 노드는 keep인 것만, Attacks·Supersedes 간선은 양끝이 모두 keep일 때만 유지한다. Execs·Requires는 버린다(tier-0 서브케이스는 Evaluate 전용이라 run/do가 없다). pkg/graph.subGraph의 간선 재배선 규약(양끝 포함 시만) 대응 — tier0SubCase가 이 사본을 assembleCase에 넘겨 서브그래프를 조립한다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// filterCase builds a copy of an ast.Case keeping only the nodes in the keep set. A
// node survives when it is in keep; an Attacks/Supersedes edge survives only when both
// endpoints are in keep. Execs and Requires are dropped (a tier-0 sub-case is
// Evaluate-only, with no run/do). This mirrors pkg/graph.subGraph's edge-rewiring rule
// (kept only when both endpoints are included) — tier0SubCase hands this copy to
// assembleCase to build the sub-graph.
func filterCase(c ast.Case, keep map[string]bool) ast.Case {
	out := ast.Case{Name: c.Name, Line: c.Line}
	for _, n := range c.Nodes {
		if keep[n.Name] {
			out.Nodes = append(out.Nodes, n)
		}
	}
	for _, at := range c.Attacks {
		if keep[at.Attacker] && keep[at.Target] {
			out.Attacks = append(out.Attacks, at)
		}
	}
	for _, sp := range c.Supersedes {
		if keep[sp.Superseder] && keep[sp.Superseded] {
			out.Supersedes = append(out.Supersedes, sp)
		}
	}
	return out
}
