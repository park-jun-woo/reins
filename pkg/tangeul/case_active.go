//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what CaseActive — gen의 tanglCaseActive 헬퍼 대응. EvaluateCase 결과에서 어느 워런트든 Verdict > 0이면 활성으로 판정한다. checking 클로저와 틱 `까지` 종료 조건이 케이스 활성 여부를 이걸로 합성한다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// CaseActive reports whether any warrant result is active (Verdict > 0), the
// counterpart of gen's tanglCaseActive helper. Checking closures and tick
// "until" conditions compose a case's activeness through this.
func CaseActive(results []toulmin.EvalResult) bool {
	for _, r := range results {
		if r.Verdict > 0 {
			return true
		}
	}
	return false
}
