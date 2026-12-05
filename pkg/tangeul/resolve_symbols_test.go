//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestResolveSymbols — 전량 심볼 검사 전 분기 고정: 등록 술어/액션·checking(비별칭)·bare 일반 규칙·run 간선(Func nil)은 통과, 미등록 술어·별칭 checking·bare 반박·인라인 규칙 참조·미등록 액션은 각각 에러.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestResolveSymbols: every branch of the whole-document symbol check —
// registered predicates/actions, unaliased checking, bare general rules, and
// run edges (nil Func) pass; an unregistered predicate, an alias-qualified
// checking, a bare counter, an inline-rule reference, and an unregistered
// action each fail.
func TestResolveSymbols(t *testing.T) {
	reg := NewRegistry()
	if err := reg.RegisterPred("센서", "isOn", Pred{Fn: func(toulmin.Context, toulmin.Specs) (float64, any) { return 1.0, nil }}); err != nil {
		t.Fatal(err)
	}
	if err := reg.RegisterAction("팔", "move", func(toulmin.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	doc := func(cases ...ast.Case) *ast.Document {
		return &ast.Document{Path: "t.md", Subject: "테스트", Cases: cases}
	}

	t.Run("all resolved", func(t *testing.T) {
		a := doc(ast.Case{Name: "케이스", Nodes: []ast.Node{
			{Name: "가", Using: &ast.Ref{Alias: "센서", Name: "isOn"}},
			{Name: "나", Checking: &ast.Ref{Name: "케이스"}},
			{Name: "다"}, // bare general
		}, Execs: []ast.Exec{
			{Kind: ast.RunExec, Node: "가", Case: "케이스"}, // Func nil → skipped
			{Kind: ast.DoExec, Node: "가", Func: &ast.Ref{Alias: "팔", Name: "move"}},
		}})
		if err := resolveSymbols(a, reg); err != nil {
			t.Fatalf("resolveSymbols: %v", err)
		}
	})

	t.Run("unregistered predicate", func(t *testing.T) {
		a := doc(ast.Case{Name: "케이스", Nodes: []ast.Node{
			{Name: "가", Using: &ast.Ref{Alias: "센서", Name: "isOff"}},
		}})
		mustErrContains(t, resolveSymbols(a, reg), "unregistered predicate")
	})

	t.Run("aliased checking unsupported", func(t *testing.T) {
		a := doc(ast.Case{Name: "케이스", Nodes: []ast.Node{
			{Name: "가", Checking: &ast.Ref{Alias: "외부", Name: "케이스"}},
		}})
		mustErrContains(t, resolveSymbols(a, reg), "alias-qualified checking")
	})

	t.Run("bare counter rejected", func(t *testing.T) {
		a := doc(ast.Case{Name: "케이스", Nodes: []ast.Node{
			{Name: "가", Role: ast.CounterRule},
		}})
		mustErrContains(t, resolveSymbols(a, reg), "bare counter/except rule")
	})

	t.Run("inline rule unsupported", func(t *testing.T) {
		a := doc(ast.Case{Name: "케이스", Nodes: []ast.Node{{Name: "인라인"}}})
		a.Rules = []ast.InlineRule{{Name: "인라인"}}
		mustErrContains(t, resolveSymbols(a, reg), "inline rule")
	})

	t.Run("unregistered action", func(t *testing.T) {
		a := doc(ast.Case{Name: "케이스", Nodes: []ast.Node{{Name: "가"}}, Execs: []ast.Exec{
			{Kind: ast.DoExec, Node: "가", Func: &ast.Ref{Alias: "팔", Name: "stop"}},
		}})
		mustErrContains(t, resolveSymbols(a, reg), "unregistered action")
	})
}
