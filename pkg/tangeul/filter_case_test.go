//ff:func feature=tangeul type=helper control=sequence
//ff:what TestFilterCase — keep 집합 사본 전 분기 고정: keep 노드만 남고, Attacks·Supersedes는 양끝 모두 keep일 때만 유지되며, Execs는 버려지고 Name/Line은 보존된다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestFilterCase: only kept nodes survive; an Attack/Supersede edge survives
// only when both endpoints are kept; Execs are dropped; Name/Line copy over.
func TestFilterCase(t *testing.T) {
	c := ast.Case{
		Name: "케이스", Line: 7,
		Nodes: []ast.Node{{Name: "가"}, {Name: "나"}, {Name: "다"}},
		Attacks: []ast.Attack{
			{Attacker: "가", Target: "나"}, {Attacker: "가", Target: "다"},
		},
		Supersedes: []ast.Supersede{
			{Superseder: "나", Superseded: "가"}, {Superseder: "다", Superseded: "가"},
		},
		Execs: []ast.Exec{{Kind: ast.DoExec, Node: "가"}},
	}
	out := filterCase(c, map[string]bool{"가": true, "나": true})
	if out.Name != "케이스" || out.Line != 7 {
		t.Fatalf("header = (%q, %d), want (케이스, 7)", out.Name, out.Line)
	}
	if len(out.Nodes) != 2 || out.Nodes[0].Name != "가" || out.Nodes[1].Name != "나" {
		t.Fatalf("nodes = %+v, want [가 나]", out.Nodes)
	}
	if len(out.Attacks) != 1 || out.Attacks[0].Target != "나" {
		t.Fatalf("attacks = %+v, want only 가→나", out.Attacks)
	}
	if len(out.Supersedes) != 1 || out.Supersedes[0].Superseder != "나" {
		t.Fatalf("supersedes = %+v, want only 나 배제 가", out.Supersedes)
	}
	if out.Execs != nil {
		t.Fatalf("execs = %+v, want dropped", out.Execs)
	}
}
