//ff:func feature=tangeul type=helper control=sequence
//ff:what Doc.Internals — tangl:내부 선언(ast.Internal 목록)을 노출한다. 틱 실행기는 이 phase에 만들지 않는다 — 퀘스트 루프와 결합돼야 하므로 Phase004 드라이버가 소유한다. 이 phase는 선언을 노출만 한다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// Internals exposes the tangl:Internal declarations. The tick runner is not
// built in this phase — it must couple to the quest loop, so the Phase004 driver
// owns it; this phase only exposes the declarations.
func (d *Doc) Internals() []ast.Internal {
	return d.AST.Internals
}
