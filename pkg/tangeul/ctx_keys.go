//ff:type feature=tangeul type=model
//ff:what 예약 toulmin ctx 키. CtxGate — 술어(RulePred/GatePred)가 gate.Context를 꺼내는 키(pkg/graph의 gctxKey 대응, export). CtxVerdict — GatePred가 턴 1회분 quest.Verdict를 메모이즈하는 키(어느 술어가 먼저 요구하든 게이트 평가는 턴당 정확히 1회, 이중평가 금지).

package tangeul

// CtxGate is the reserved toulmin-context key under which a gate.Context is stored so
// predicates (RulePred/GatePred) can read it back (the exported counterpart of
// pkg/graph's gctxKey). CtxVerdict is the key under which GatePred memoizes one turn's
// quest.Verdict — whichever predicate first demands it, the gate is evaluated exactly
// once per turn (no double evaluation).
const (
	CtxGate    = "reins.gctx"
	CtxVerdict = "reins.verdict"
)
