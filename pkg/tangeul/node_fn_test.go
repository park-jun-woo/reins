//ff:func feature=tangeul type=helper control=sequence
//ff:what TestNodeFn — 노드 술어 해석 3분기 고정: Using이면 registry 술어(Fn·ID·Needs), Checking이면 검토 술어 합성(대상 케이스명 ID), bare면 항진(alwaysActive, 노드명 ID).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestNodeFn: the three node-predicate resolutions — using → registry predicate
// (Fn, ID, Needs), checking → composed checking predicate keyed by the target
// case name, bare → the tautology with the node's own name.
func TestNodeFn(t *testing.T) {
	reg := NewRegistry()
	if err := reg.RegisterPred("센서", "isOn", Pred{
		Fn:    func(toulmin.Context, toulmin.Specs) (float64, any) { return 1.0, "hit" },
		Needs: []string{"전원"},
	}); err != nil {
		t.Fatal(err)
	}

	t.Run("using", func(t *testing.T) {
		n := ast.Node{Name: "플래그", Using: &ast.Ref{Alias: "센서", Name: "isOn"}}
		fn, id, needs := nodeFn(nil, n, reg)
		if fn == nil || id == "" {
			t.Fatalf("using: fn=%v id=%q, want registry predicate", fn, id)
		}
		if len(needs) != 1 || needs[0] != "전원" {
			t.Fatalf("using: needs=%v, want [전원]", needs)
		}
		if ok, ev := fn(toulmin.NewContext(), nil); ok != 1.0 || ev != "hit" {
			t.Fatalf("using: fn = (%v,%v), want (true,hit)", ok, ev)
		}
	})

	t.Run("checking", func(t *testing.T) {
		g := toulmin.NewGraph("대상")
		g.Rule(asRuleFunc(alwaysActive))
		cases := map[string]*caseRT{"대상": {name: "대상", g: g}}
		n := ast.Node{Name: "검토", Checking: &ast.Ref{Name: "대상"}}
		fn, id, needs := nodeFn(cases, n, reg)
		if id != "대상" || needs != nil {
			t.Fatalf("checking: id=%q needs=%v, want 대상/nil", id, needs)
		}
		if ok, _ := fn(toulmin.NewContext(), nil); ok != 1.0 {
			t.Fatal("checking: composed predicate inactive on an active target case")
		}
	})

	t.Run("bare", func(t *testing.T) {
		n := ast.Node{Name: "유효"}
		fn, id, needs := nodeFn(nil, n, reg)
		if id != "유효" || needs != nil {
			t.Fatalf("bare: id=%q needs=%v, want 유효/nil", id, needs)
		}
		if ok, ev := fn(nil, nil); ok != 1.0 || ev != nil {
			t.Fatalf("bare: fn = (%v,%v), want tautology (true,nil)", ok, ev)
		}
	})
}
