//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestResolveNode — 케이스 노드 심볼 검사 전 분기 고정: 등록 술어·비별칭 checking·bare 일반 규칙은 통과, 미등록 술어·별칭 checking·bare 반박·인라인 동명 bare는 각각 에러.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestResolveNode: a registered using-predicate, an unaliased checking clause,
// and a bare general rule pass; an unregistered predicate, an alias-qualified
// checking, a bare counter, and a bare node shadowed by an inline rule fail.
func TestResolveNode(t *testing.T) {
	reg := NewRegistry()
	if err := reg.RegisterPred("센서", "isOn", Pred{Fn: func(toulmin.Context, toulmin.Specs) (float64, any) { return 1.0, nil }}); err != nil {
		t.Fatal(err)
	}
	a := &ast.Document{Path: "t.md"}
	inline := map[string]bool{"인라인": true}

	if err := resolveNode(a, ast.Node{Name: "가", Using: &ast.Ref{Alias: "센서", Name: "isOn"}}, inline, reg); err != nil {
		t.Fatalf("registered using: %v, want pass", err)
	}
	err := resolveNode(a, ast.Node{Name: "가", Using: &ast.Ref{Alias: "센서", Name: "isOff"}}, inline, reg)
	mustErrContains(t, err, "unregistered predicate")

	if err := resolveNode(a, ast.Node{Name: "나", Checking: &ast.Ref{Name: "대상"}}, inline, reg); err != nil {
		t.Fatalf("unaliased checking: %v, want pass", err)
	}
	err = resolveNode(a, ast.Node{Name: "나", Checking: &ast.Ref{Alias: "외부", Name: "대상"}}, inline, reg)
	mustErrContains(t, err, "alias-qualified checking")

	if err := resolveNode(a, ast.Node{Name: "유효"}, inline, reg); err != nil {
		t.Fatalf("bare general: %v, want pass", err)
	}
	err = resolveNode(a, ast.Node{Name: "다", Role: ast.CounterRule}, inline, reg)
	mustErrContains(t, err, "bare counter/except rule")
	err = resolveNode(a, ast.Node{Name: "인라인"}, inline, reg)
	mustErrContains(t, err, "inline rule")
}
