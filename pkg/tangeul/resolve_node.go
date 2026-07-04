//ff:func feature=tangeul type=helper control=selection level=error
//ff:what resolveNode — 케이스 노드 하나의 심볼 검사(resolveSymbols에서 추출): Using 술어는 registry 존재 확인, 별칭 한정 checking은 거부, bare 노드는 일반 규칙만 허용하고 동명 인라인 규칙을 거부한다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// resolveNode checks one case node's symbol (extracted from resolveSymbols): a
// using-predicate must resolve in the registry, an alias-qualified checking
// clause is rejected (cross-document checking is Phase006+), and a bare node
// must be a general rule not shadowed by a same-named inline rule.
func resolveNode(a *ast.Document, n ast.Node, inline map[string]bool, reg *Registry) error {
	switch {
	case n.Using != nil:
		if _, ok := reg.pred(n.Using.Alias, n.Using.Name); !ok {
			return errAt(a.Path, n.Line, "unregistered predicate `%s`.`%s`", n.Using.Alias, n.Using.Name)
		}
	case n.Checking != nil:
		if n.Checking.Alias != "" {
			return errAt(a.Path, n.Line, "alias-qualified checking `%s`.`%s` not yet supported", n.Checking.Alias, n.Checking.Name)
		}
	default: // bare node — no using, no checking
		if n.Role != ast.GeneralRule {
			return errAt(a.Path, n.Line, "bare counter/except rule `%s` must bind a predicate (implicit tautology rebuttal is unsafe)", n.Name)
		}
		if inline[n.Name] {
			return errAt(a.Path, n.Line, "inline rule `%s` not yet supported", n.Name)
		}
	}
	return nil
}
