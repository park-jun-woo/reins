//ff:type feature=quest type=model
//ff:what 한 번의 게이트 평가 기록(감사 로그 1줄). Kind는 판정("")과 생성 에러(KindGenerateError, try 불소비)를 가른다. RootCause/Facts/Feedback은 조립 재료의 영속본(Reason은 요약). additive — 구 세션 JSON은 zero value로 하위 호환.

package quest

// Attempt is one gate evaluation logged against an item (audit trail). Kind splits a
// judged turn ("") from a generation error (KindGenerateError, which consumes no try —
// decision 2). RootCause/Facts/Feedback persist the assembly material so a later turn
// can rebuild the prompt from the Log alone (Reason is the one-line summary). The last
// four fields are additive: absent in an old session JSON, they decode to zero values,
// so pre-Phase003 sessions load unchanged.
type Attempt struct {
	Try     int    `json:"try"`
	Kind    string `json:"kind,omitempty"`
	Outcome string `json:"outcome"`
	Reason  string `json:"reason,omitempty"`
	// Additive assembly material (backward compatible — zero value when absent):
	RootCause string `json:"root_cause,omitempty"`
	Facts     []Fact `json:"facts,omitempty"`
	Feedback  string `json:"feedback,omitempty"`
}

// KindGenerateError is the Kind of a generation-error Attempt. Assembly and try
// counting identify a generation error by this discriminator, not by matching the
// RootCause string (decision 2's kind split).
const KindGenerateError = "generate-error"
