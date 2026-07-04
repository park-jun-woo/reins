//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestAssembleCaseBranches — assembleCase를 직접 호출해 전 분기 고정: 커피 픽스처의 케이스들(일반/반박/예외 롤, With 상수, Attacks)과 합성 케이스(Qualified·Level·Supersedes)를 조립해 caseRT의 그래프·노드·바인딩이 생성되는지 검증한다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestAssembleCaseBranches: assembleCase invoked directly — the coffee fixture's
// cases exercise the general/counter/except roles, With constants, and Attacks;
// a synthetic case adds Qualified, Level, and Supersedes. Each assembly yields a
// caseRT with the graph, node map, and binds populated.
func TestAssembleCaseBranches(t *testing.T) {
	d, _ := loadCoffee(t)

	// Coffee cases: general + counter + except roles, With terms, Attacks edges.
	cases := make(map[string]*caseRT, len(d.AST.Cases))
	for _, c := range d.AST.Cases {
		rt, err := assembleCase(d.AST, c, d.reg, cases)
		if err != nil {
			t.Fatalf("assembleCase(%s): %v", c.Name, err)
		}
		if rt.name != c.Name || rt.g == nil {
			t.Fatalf("caseRT for %s = %+v, want named graph", c.Name, rt)
		}
		if len(rt.nodes) != len(c.Nodes) || len(rt.binds) != len(c.Nodes) {
			t.Fatalf("%s: nodes=%d binds=%d, want %d each", c.Name, len(rt.nodes), len(rt.binds), len(c.Nodes))
		}
		cases[c.Name] = rt
	}

	// Synthetic case: Qualified, Level, and Supersedes (absent from the fixture).
	q := 0.7
	syn := ast.Case{
		Name: "합성",
		Nodes: []ast.Node{
			{Name: "가", Qualified: &q, Level: ast.LevelReview},
			{Name: "나", Role: ast.CounterRule, Level: ast.LevelFail},
		},
		Supersedes: []ast.Supersede{{Superseder: "나", Superseded: "가"}},
	}
	doc := &ast.Document{Subject: "합성주제", Cases: []ast.Case{syn}}
	rt, err := assembleCase(doc, syn, NewRegistry(), map[string]*caseRT{})
	if err != nil {
		t.Fatalf("assembleCase(synthetic): %v", err)
	}
	if len(rt.nodes) != 2 || len(rt.binds) != 2 {
		t.Fatalf("synthetic caseRT: nodes=%d binds=%d, want 2 each", len(rt.nodes), len(rt.binds))
	}
}
