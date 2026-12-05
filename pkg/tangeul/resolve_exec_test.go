//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestResolveExec — exec 심볼 검사 3분기 고정: run 간선(Func nil)은 통과, 등록 액션은 통과, 미등록 액션은 위치 접두 에러.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestResolveExec: a run edge (nil Func) passes, a registered action passes,
// and an unregistered action fails with a located error.
func TestResolveExec(t *testing.T) {
	reg := NewRegistry()
	if err := reg.RegisterAction("팔", "move", func(toulmin.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	a := &ast.Document{Path: "t.md"}
	if err := resolveExec(a, ast.Exec{Kind: ast.RunExec, Node: "가", Case: "케이스"}, reg); err != nil {
		t.Fatalf("run edge: %v, want pass", err)
	}
	if err := resolveExec(a, ast.Exec{Kind: ast.DoExec, Node: "가", Func: &ast.Ref{Alias: "팔", Name: "move"}}, reg); err != nil {
		t.Fatalf("registered action: %v, want pass", err)
	}
	err := resolveExec(a, ast.Exec{Kind: ast.DoExec, Node: "가", Func: &ast.Ref{Alias: "팔", Name: "stop"}}, reg)
	mustErrContains(t, err, "unregistered action")
}
