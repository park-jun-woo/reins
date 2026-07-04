//ff:func feature=tangeul type=helper control=iteration dimension=2
//ff:what resolveSymbols — 런타임 서프라이즈 금지의 관문(설계 §3 표). Using 술어·do/undo 액션이 registry에 등록됐는지 전량 검사하고, bare 반박/예외 규칙·동명 인라인 규칙·별칭 한정 checking을 로드 에러로 거부한다. validate가 이미 본 구조(별칭 in Sees, 미해결 참조)는 재검사하지 않고 registry 존재만 확인한다. 노드 검사는 resolveNode, exec 검사는 resolveExec에 위임.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// resolveSymbols is the "no runtime surprise" gate (design §3 table). It checks
// that every using-predicate and every do/undo action resolves in the registry,
// and rejects — as load errors — a bare counter/except rule, a bare general rule
// shadowed by a same-named inline rule (not supported this phase), and an
// alias-qualified checking clause (cross-document checking is Phase006+). What
// validate already covered (alias-in-Sees, dangling refs) is not re-checked;
// only registry existence is added here.
func resolveSymbols(a *ast.Document, reg *Registry) error {
	inline := make(map[string]bool, len(a.Rules))
	for _, r := range a.Rules {
		inline[r.Name] = true
	}
	for _, c := range a.Cases {
		for _, n := range c.Nodes {
			if err := resolveNode(a, n, inline, reg); err != nil {
				return err
			}
		}
		for _, e := range c.Execs {
			if err := resolveExec(a, e, reg); err != nil {
				return err
			}
		}
	}
	return nil
}
