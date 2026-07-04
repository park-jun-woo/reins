//ff:type feature=tangeul type=model
//ff:what NodeBind — 조립 시 확정된 노드별 바인딩 메타. Name(노드명), ID(Fact/RootCause에 찍힐 규칙 ID), Needs(ground 의존), Role(일반/반박/예외), Short(이 노드의 toulmin ruleID 단축명 — 수집된 TraceEntry.Name과 매칭하는 키, pkg/graph의 Node.shortName 대응). Phase002 판정 환원(collectRemaining)이 Short로 trace 엔트리를 노드에 되찾는다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// NodeBind is the per-node binding metadata fixed at assembly time: the node
// Name, the rule ID (stamped on Facts / RootCause), the ground Needs, the Role
// (general/counter/except), and Short (the node's toulmin ruleID short name — the
// key that matches a collected TraceEntry.Name back to this node, the counterpart
// of pkg/graph's Node.shortName). Phase002's verdict reduction (collectRemaining)
// uses Short to recover a trace entry for each node.
type NodeBind struct {
	Name  string
	ID    string
	Needs []string
	Role  ast.Role
	Short string
}
