//ff:type feature=cli type=model
//ff:what 턴 런타임의 예약 toulmin ctx 키(§2 표). ctxItem/ctxSubmission은 문서 필수 필드명과 일치해야 하는 드라이버 입력(*quest.Item / raw 제출 string). ctxAuto는 내부 틱 드라이버만 세우는 자동 구동 플래그(미설정=수동). ctxSystem/ctxPrompt는 조립 액션 산출물. ctxNow는 틱 시작 1회 주입 UTC RFC3339(잠금·기록의 결정론). ctxGateErr는 Prepare 에러의 ctx 표면(판정 불발 시 드라이버가 명령 에러로 승격). ctxRecorded는 recordAttempt 발화 마크(기록 불변식 대조용). verdict 메모 키는 tangeul.CtxVerdict.

package cli

// Reserved turn-runtime toulmin ctx keys (README §2 table). ctxItem/ctxSubmission must
// equal the document's required field names because tangl.Required checks them by name.
// A turn's ctx lives exactly one tick — a fresh ctx per tick — so the once guards bound
// duplicate firing within one cascade only.
const (
	ctxItem       = "아이템"            // *quest.Item (driver-set, required field)
	ctxSubmission = "제출물"            // string raw submission (submit driver or 생성.complete)
	ctxAuto       = "reins.auto"     // bool — internal tick driver only (unset = manual)
	ctxSystem     = "reins.system"   // string — 조립.composeFromLog output
	ctxPrompt     = "reins.prompt"   // string — 조립.composeFromLog output
	ctxNow        = "reins.now"      // string UTC RFC3339 — injected once at tick start
	ctxGateErr    = "reins.gateerr"  // error — Prepare error surfaced by the gate predicate
	ctxRecorded   = "reins.recorded" // bool — set when recordAttempt fires (invariant check)
)
