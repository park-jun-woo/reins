//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what resolveExec — exec 하나의 심볼 검사(resolveSymbols에서 추출): run 간선(Func nil)은 통과(대상 케이스는 validate가 검사), do/undo 액션은 registry 존재를 확인한다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// resolveExec checks one exec's symbol (extracted from resolveSymbols): a run
// edge (nil Func) passes — its target case is already checked by validate — and
// a do/undo action must resolve in the registry.
func resolveExec(a *ast.Document, e ast.Exec, reg *Registry) error {
	if e.Func == nil {
		return nil
	}
	if _, ok := reg.action(e.Func.Alias, e.Func.Name); !ok {
		return errAt(a.Path, e.Line, "unregistered action `%s`.`%s`", e.Func.Alias, e.Func.Name)
	}
	return nil
}
