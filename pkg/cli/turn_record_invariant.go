//ff:func feature=cli type=helper control=sequence level=error
//ff:what recordInvariant — Run 종료 후 "CtxVerdict 존재 ⇒ recordAttempt 발화(CtxRecorded 마크)"를 대조한다(결정 1 이중 보장). verdict가 있는데 기록 마크가 없으면 불변식 위반 에러 — `게이트 통과`가 `판정 완료`보다 먼저 평가돼 CtxVerdict를 채우는 문서 선언 순서에 기록의 정확히-한-번이 의존하므로, 재정렬·편집 사고를 실행기가 구조적으로 잡는다.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// recordInvariant checks, after a Run, that "CtxVerdict present ⇒ recordAttempt fired
// (CtxRecorded marked)" (decision 1's double guarantee). A verdict without the record mark
// is an invariant violation: recording's exactly-once depends on the document declaration
// order (`게이트 통과` evaluated before `판정 완료` fills CtxVerdict), so the runner
// structurally catches a reorder or edit accident.
func recordInvariant(ctx toulmin.Context) error {
	if _, ok := verdictOf(ctx); !ok {
		return nil
	}
	if _, ok := ctx.Get(ctxRecorded); ok {
		return nil
	}
	return fmt.Errorf("turn: record invariant violated — CtxVerdict present but recordAttempt did not fire (check the `게이트 통과`/`판정 완료` declaration order in turn.md)")
}
