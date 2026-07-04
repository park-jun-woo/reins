//ff:type feature=tangeul type=model
//ff:what Registry — 백틱 심볼(alias.name)→Go 함수의 결정론적 매핑. 술어(preds, 순수 판정)와 액션(acts, 부수효과 실행)은 별도 네임스페이스라 권한 비대칭을 기계가 강제한다(술어 자리 액션·역은 로드 에러). 이중 맵: alias→name→값.

package tangeul

// Registry is the deterministic mapping from a document's backtick symbols
// (`alias`.`name`) to Go functions. Predicates (pure judgments) and actions
// (side-effecting executions) live in separate namespaces: a predicate slot
// referencing an action (or the reverse) fails at load, which is how the
// framework mechanically enforces the L1/L2/L3 authority asymmetry — a symbol
// registered only as an action can never be used where a judgment is expected.
type Registry struct {
	preds map[string]map[string]Pred       // alias → name → Pred
	acts  map[string]map[string]ActionFunc // alias → name → ActionFunc
}
