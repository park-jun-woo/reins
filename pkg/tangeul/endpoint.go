//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what endpoint — 이름으로 tangl:업무 엔드포인트(ast.Endpoint)를 조회한다. 없으면 (zero, false). Doc.Run이 필수 필드·실행 케이스를 읽는 데 쓴다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// endpoint looks up a tangl:Provides endpoint by name, used by Doc.Run to read
// its required fields and run cases.
func (d *Doc) endpoint(name string) (ast.Endpoint, bool) {
	for _, ep := range d.AST.Provides {
		if ep.Name == name {
			return ep, true
		}
	}
	return ast.Endpoint{}, false
}
