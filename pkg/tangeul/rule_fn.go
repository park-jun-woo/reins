//ff:func feature=tangeul type=helper control=sequence
//ff:what asRuleFunc — PredFunc를 toulmin이 받는 무명 func 시그니처로 변환한다. toulmin.toRuleFunc는 명명 타입 PredFunc를 인식하지 못하고 리터럴 func(Context, Specs)(float64, any)만 허용하므로, 등록 전 무명 클로저로 감싼다. 이 래퍼는 소스 위치가 하나라 모든 노드의 funcID가 같아지지만, 노드별 nodeSpec가 ruleID를 유일화한다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// asRuleFunc converts a PredFunc into the unnamed func signature toulmin
// accepts. toulmin.toRuleFunc does not recognize the named PredFunc type — only
// the literal func(Context, Specs)(float64, any) — so registration wraps it in an
// unnamed closure. This wrapper shares one source location, so every node's
// funcID collides, but the per-node nodeSpec keeps each ruleID distinct.
func asRuleFunc(fn PredFunc) func(toulmin.Context, toulmin.Specs) (float64, any) {
	return func(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
		return fn(ctx, specs)
	}
}
