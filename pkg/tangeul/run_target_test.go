//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestRunTarget — run 간선 단일성 고정: run 없음→"", do 사이 run 하나→그 케이스명, run 둘→에러(노드당 RunGraph 하나).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestRunTarget: no run edge yields ""; a single run edge among dos yields its
// case name; two run edges on one node error (one RunGraph per node).
func TestRunTarget(t *testing.T) {
	doRef := &ast.Ref{Alias: "팔", Name: "move"}

	got, err := runTarget("케이스", "노드", []ast.Exec{{Kind: ast.DoExec, Func: doRef}})
	if err != nil || got != "" {
		t.Fatalf("no run: (%q, %v), want (\"\", nil)", got, err)
	}

	got, err = runTarget("케이스", "노드", []ast.Exec{
		{Kind: ast.DoExec, Func: doRef},
		{Kind: ast.RunExec, Case: "다음"},
	})
	if err != nil || got != "다음" {
		t.Fatalf("single run: (%q, %v), want (다음, nil)", got, err)
	}

	_, err = runTarget("케이스", "노드", []ast.Exec{
		{Kind: ast.RunExec, Case: "다음"},
		{Kind: ast.RunExec, Case: "또다음"},
	})
	if err == nil {
		t.Fatal("two run edges: want error, got nil")
	}
}
