//ff:func feature=tangeul type=helper control=sequence
//ff:what nodeFn — gen/node_fn.go의 런타임 대응. 케이스 노드가 등록할 규칙 함수를 해석한다: Using Ref→registry 술어 fn(+ID+Needs), 별칭 없는 Checking→checkingFn 클로저(대상 케이스 Evaluate), 둘 다 없으면 bare→alwaysActive(항진 워런트). 존재는 resolveSymbols가 이미 보증하므로 조회 실패를 재검사하지 않는다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// nodeFn resolves the rule function a case node registers (the runtime
// counterpart of gen/node_fn.go): a using Ref binds to the registry predicate's
// fn (with its ID and Needs), an unaliased checking clause binds to a checkingFn
// closure that Evaluates the target case, and a bare node binds to alwaysActive
// (tautology warrant). Existence is already guaranteed by resolveSymbols, so the
// lookups are not re-checked here.
func nodeFn(cases map[string]*caseRT, n ast.Node, reg *Registry) (PredFunc, string, []string) {
	if n.Using != nil {
		p, _ := reg.pred(n.Using.Alias, n.Using.Name)
		return p.Fn, p.ID, p.Needs
	}
	if n.Checking != nil {
		return checkingFn(cases, n.Checking.Name), n.Checking.Name, nil
	}
	return alwaysActive, n.Name, nil
}
