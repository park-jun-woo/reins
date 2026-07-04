//ff:func feature=tangeul type=helper control=selection
//ff:what certaintyMet — gen/certainty_expr.go 대응. `if <op> N% certain` 게이트를 self.Verdict 비교로 판정한다(임계 = N/50 - 1). do 발화 전 확신도 문턱을 넘었는지 확인한다.

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// certaintyMet evaluates an "if <op> N% certain" gate as a self.Verdict
// comparison (threshold = N/50 - 1), the runtime counterpart of
// gen/certainty_expr.go — used to decide whether a do fires.
func certaintyMet(c *ast.Certainty, verdict float64) bool {
	threshold := float64(c.Percent)/50.0 - 1.0
	switch c.Op {
	case "above":
		return verdict > threshold
	case "less than":
		return verdict < threshold
	case "at most":
		return verdict <= threshold
	default: // "at least"
		return verdict >= threshold
	}
}
