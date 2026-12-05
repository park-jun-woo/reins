//ff:func feature=cli type=helper control=sequence
//ff:what autoOf — ctx의 실행 모드(ctxAuto)를 bool로 꺼낸다. 부재·타입 불일치는 false(수동). 내부 틱 드라이버만 true를 세우므로(newTurnCtx), predIsAuto와 gateVerdict가 공유하는 단일 조회다 — 자동/수동 판별이 이 한 곳에 환원된다.

package cli

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// autoOf extracts the run mode under ctxAuto as a bool, false (manual) when absent or
// mistyped. Only the internal tick driver sets it true (see newTurnCtx), so it is the
// shared lookup for predIsAuto and gateVerdict — the manual/automatic distinction reduces
// to this one place.
func autoOf(ctx toulmin.Context) bool {
	v, ok := ctx.Get(ctxAuto)
	if !ok {
		return false
	}
	b, _ := v.(bool)
	return b
}
