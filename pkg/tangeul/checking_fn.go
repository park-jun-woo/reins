//ff:func feature=tangeul type=helper control=sequence
//ff:what checkingFn — gen/render_checking_wrapper.go의 런타임 클로저. 같은 문서의 대상 케이스 그래프를 Evaluate(순수, 부수효과 없음)하고 CaseActive(어느 워런트든 Verdict>0)를 판정으로 반환한다. run/do는 절대 발화하지 않는다. cases 맵을 캡처해 호출 시점 조회하므로 대상 케이스의 앞참조가 안전하다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// checkingFn is the runtime closure for gen/render_checking_wrapper.go: it
// Evaluates the same-document target case's graph (pure, no side effects) and
// returns CaseActive (any warrant Verdict>0) as its judgment — a checking node
// never fires run/do. It captures the cases map and resolves the target at call
// time, so forward-referencing a later-declared case is safe.
func checkingFn(cases map[string]*caseRT, target string) PredFunc {
	return func(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
		results, err := cases[target].g.Evaluate(ctx)
		if err != nil {
			return -1.0, err
		}
		if CaseActive(results) {
			return 1.0, results
		}
		return -1.0, results
	}
}
