//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what constSpecOf — `with <용어>` 항의 정의 상수를 ConstSpec으로 만든다. a.Defs에서 term을 찾아 Value를 리터럴 파싱(parseConstLiteral)해 싣는다. validate의 checkWithRefs가 term 존재를 이미 보증하지만, 못 찾으면 이름만 든 ConstSpec을 반환해 조립이 깨지지 않게 한다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// constSpecOf turns a "with <term>" clause's definition constant into a
// ConstSpec, looking term up in a.Defs and parsing its literal value
// (parseConstLiteral). validate.checkWithRefs already guarantees the term
// exists; if it is somehow absent, a name-only ConstSpec is returned so assembly
// never panics.
func constSpecOf(a *ast.Document, term string) ConstSpec {
	for _, d := range a.Defs {
		if d.Name == term {
			return ConstSpec{Name: d.Name, Value: parseConstLiteral(d.Value)}
		}
	}
	return ConstSpec{Name: term}
}
