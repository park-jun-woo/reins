//ff:type feature=cli type=model
//ff:what fakeDef — 턴 테스트용 구성 가능한 gate.Definition 더블. short(설정 시 Prepare가 그 short verdict 반환 — 다섯 Outcome 골든), prepErr(설정 시 Prepare 에러 — 판정 불발), renders(설정 시 Render 호출 계수 — 틱 멱등성) 세 필드로 골든·차단기·멱등성 테스트가 필요한 게이트 행동을 한 더블로 조립한다.

package cli

import "github.com/park-jun-woo/reins/pkg/quest"

// fakeDef is a configurable gate.Definition double for the turn tests: short (when set,
// Prepare returns that short verdict — the five-outcome golden), prepErr (when set, Prepare
// errors — a judgment miss), and renders (when set, counts Render calls — tick idempotency).
// One double covers the gate behaviors the golden, breaker, and idempotency tests need.
type fakeDef struct {
	short   *quest.Verdict
	prepErr error
	renders *int
}
