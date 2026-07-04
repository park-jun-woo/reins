//ff:type feature=cli type=model
//ff:what GenerateError — 생성 단계(생성.complete) 실패를 감싸는 sentinel 래퍼. 틱 드라이버가 errors.As로 이걸 식별해 "기록하되 try 불소비 + 연속 실패 차단"(결정 2)으로 처리하고, 그 외 에러(영속화·엔진)와 구분한다. Unwrap으로 원문 백엔드 에러를 노출해 backendErrorVerdict가 Fact로 싣는다.

package cli

// GenerateError wraps a generation-stage failure (a 생성.complete backend error) so the
// tick driver can identify it via errors.As and apply "record but consume no try + break
// on consecutive failures" (decision 2), distinct from persistence/engine errors that are
// fatal. Unwrap exposes the original backend error for backendErrorVerdict to record as a
// Fact.
type GenerateError struct {
	Err error
}

// Error renders the wrapped generation failure.
func (e *GenerateError) Error() string { return "generate: " + e.Err.Error() }
