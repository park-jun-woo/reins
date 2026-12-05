//ff:type feature=tangeul type=model
//ff:what PredFunc — 술어 함수 시그니처. toulmin 규칙 함수와 동일해 toRuleFunc 호환(그대로 g.Rule/Counter/Except에 등록). 순수 판정만 하고 부수효과가 없다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// PredFunc is a predicate's function signature. It is identical to a toulmin
// rule function (toRuleFunc-compatible), so it registers directly via
// g.Rule/Counter/Except. A predicate is a pure judgment with no side effects.
type PredFunc func(ctx toulmin.Context, specs toulmin.Specs) (float64, any)
