//ff:func feature=tangeul type=helper control=iteration dimension=2
//ff:what tier1GroundNames — tier1 위반 노드(일반 롤 아님 && Needs 비어있지 않음)가 선언한 ground 이름들의 합집합을 문서 순서(첫 등장 기준)로 중복 없이 모은다. GateVerdict가 tier0 통과 후 이 이름들만 provider로 lazy resolve해 gate.Context.Grounds에 채운다. pkg/graph.tier1GroundNames 대응 — tier 분류 기준이 노드 .Needs가 아니라 바인딩 Pred.Needs(NodeBind.Needs)인 것만 다르다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// tier1GroundNames collects the union of ground names declared by tier-1 violation
// nodes (non-general role with a non-empty Needs), deduplicated and in document order
// (by first appearance). After tier-0 passes, GateVerdict resolves only these names
// lazily and populates gate.Context.Grounds. The counterpart of
// pkg/graph.tier1GroundNames — the only difference is that tier membership comes from
// the binding's Pred.Needs (NodeBind.Needs), not a node's own .Needs.
func tier1GroundNames(rt *caseRT) []string {
	seen := make(map[string]bool)
	var names []string
	for _, b := range rt.binds {
		if b.Role == ast.GeneralRule || len(b.Needs) == 0 {
			continue
		}
		for _, name := range b.Needs {
			if seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}
