//ff:type feature=tangeul type=model
//ff:what Pred — 술어 등록 단위. ID는 Fact.Rule/Verdict.RootCause에 찍히는 규칙 ID(비면 "alias.name"). Needs는 ground 의존 선언(비면 tier-0, staged eval은 Phase002 소유). Fn은 판정 함수.

package tangeul

// Pred is a predicate registration unit. ID is the rule ID stamped on
// Fact.Rule / Verdict.RootCause (defaults to "alias.name" when empty). Needs
// declares ground dependencies (empty means tier-0; staged evaluation is owned
// by Phase002 — this phase only carries the declaration through NodeBind).
type Pred struct {
	ID    string
	Fn    PredFunc
	Needs []string
}
