//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what hasDoOrUndo — gen/has_do_or_undo.go 대응. execs에 do/undo 간선이 하나라도 있는지(= run 간선만 있는 게 아닌지) 판단한다. 노드에 RunOn 핸들러가 필요한지 결정한다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// hasDoOrUndo reports whether execs contains any do or undo edge (as opposed to
// only a run edge), which decides whether a node needs a RunOn handler at all —
// the counterpart of gen/has_do_or_undo.go.
func hasDoOrUndo(execs []ast.Exec) bool {
	for _, e := range execs {
		if e.Kind == ast.DoExec || e.Kind == ast.UndoExec {
			return true
		}
	}
	return false
}
