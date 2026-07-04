//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestHasDoOrUndo — do/undo 간선이 하나라도 있으면 true, run 뿐이거나 빈 목록이면 false를 테이블로 검증한다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestHasDoOrUndo: true iff at least one exec is a do or undo edge; run-only and
// empty lists are false.
func TestHasDoOrUndo(t *testing.T) {
	cases := []struct {
		name  string
		execs []ast.Exec
		want  bool
	}{
		{"empty", nil, false},
		{"run only", []ast.Exec{{Kind: ast.RunExec}}, false},
		{"do", []ast.Exec{{Kind: ast.RunExec}, {Kind: ast.DoExec}}, true},
		{"undo", []ast.Exec{{Kind: ast.UndoExec}}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := hasDoOrUndo(c.execs); got != c.want {
				t.Fatalf("hasDoOrUndo = %v, want %v", got, c.want)
			}
		})
	}
}
