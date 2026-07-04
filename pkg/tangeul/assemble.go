//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what assemble — 문서 전체를 케이스별 toulmin.Graph로 조립한다. 두 패스: ① 모든 케이스의 노드·간선(Attacks/Supersedes)을 먼저 만들어 cases 맵을 채우고, ② 그 다음 do/undo/run exec를 부착하고 tier-0 서브케이스를 조립해 캐시한다(Phase002 staged 평가 ①단계용). run 간선(.Run(대상 그래프))과 checking 클로저가 선언 순서보다 뒤의 케이스를 앞참조할 수 있으므로 그래프 존재를 먼저 보장해야 한다(코드젠 sketch의 케이스-내 attachExecs에서 벗어난 지점).

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// assemble builds one toulmin.Graph per case in two passes: ① register every
// case's nodes and defeat/supersede edges first (populating the cases map), then
// ② attach do/undo/run execs. Both a run edge (.Run(targetGraph)) and a checking
// closure may forward-reference a case declared later, so every case graph must
// exist before execs are attached — this is the deliberate deviation from the
// codegen sketch's per-case attachExecs.
func assemble(a *ast.Document, reg *Registry) (*Doc, error) {
	cases := make(map[string]*caseRT, len(a.Cases))
	for _, c := range a.Cases {
		rt, err := assembleCase(a, c, reg, cases)
		if err != nil {
			return nil, err
		}
		cases[c.Name] = rt
	}
	for _, c := range a.Cases {
		if err := attachExecs(a.Subject, c, cases[c.Name].nodes, reg, cases); err != nil {
			return nil, err
		}
		cases[c.Name].tier0 = tier0SubCase(a, c, reg, cases)
	}
	return &Doc{Subject: a.Subject, AST: a, cases: cases, reg: reg}, nil
}
