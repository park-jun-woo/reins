//ff:type feature=tangeul type=model
//ff:what caseRT — 조립된 케이스 하나의 런타임. name(케이스명), g(케이스별 toulmin.Graph), nodes(노드명→*toulmin.Rule, 간선·exec 부착에 쓰임), binds(노드 바인딩 메타 — 판정 환원용). Phase002 추가: super(`배제한다` 간선, 문서 순서 — 공략집 곁가지 복원용), reach(노드명→배제 이행 폐포 도달수, RootCause 선택 순위 키, 로드 시 1회 전계산), tier0(Needs 없는 노드+워런트만 담은 tier-0 서브케이스 캐시 — staged 평가 ①단계).

package tangeul

import (
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// caseRT is one assembled case's runtime: its name, its own toulmin.Graph, the
// node-name → *toulmin.Rule map (used to wire defeat/supersede/exec edges), and
// the ordered node bindings (metadata consumed by the verdict reduction). Phase002
// adds super (the `excludes` edges in document order, for reconstructing the
// walkthrough's side-branches), reach (node name → transitive supersede reach, the
// ranking key selectRootCause uses, precomputed once at load), and tier0 (the
// cached tier-0 sub-case holding only the no-Needs nodes plus warrants — stage ① of
// staged evaluation).
type caseRT struct {
	name  string
	g     *toulmin.Graph
	nodes map[string]*toulmin.Rule
	binds []NodeBind
	super []ast.Supersede
	reach map[string]int
	tier0 *caseRT
}
