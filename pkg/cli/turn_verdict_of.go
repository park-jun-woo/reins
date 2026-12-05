//ff:func feature=cli type=helper control=sequence
//ff:what verdictOf — ctx의 CtxVerdict(게이트 통과 술어가 메모이즈한 판정 결과)를 quest.Verdict로 꺼낸다. 부재·타입 불일치는 (zero, false). lockPass·recordAttempt 액션과 드라이버의 렌더·불변식 대조가 공유한다.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// verdictOf extracts the CtxVerdict (the judgment result the gate predicate memoized) as a
// quest.Verdict, or (zero, false) when absent or mistyped. It is shared by the lockPass and
// recordAttempt actions and by the driver's render and invariant checks.
func verdictOf(ctx toulmin.Context) (quest.Verdict, bool) {
	v, ok := ctx.Get(tangeul.CtxVerdict)
	if !ok {
		return quest.Verdict{}, false
	}
	verdict, ok := v.(quest.Verdict)
	return verdict, ok
}
