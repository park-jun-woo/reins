//ff:func feature=tangeul type=helper control=sequence
//ff:what refServingGraph — 커피 `서빙 가능` 케이스를 tangl 코드젠이 방출할 toulmin 호출 그대로 손으로 짠 참조 그래프(코드젠 교차 검증 기준). 서로 다른 ConstSpec으로 같은 소스의 두 클로저 ruleID를 구분한다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// refServingGraph builds `서빙 가능` exactly as codegen would emit it: a general
// rule 추출 완료 attacked by an except 저온, using the same predicates. Distinct
// ConstSpecs disambiguate the two same-source closures' ruleIDs.
func refServingGraph() *toulmin.Graph {
	g := toulmin.NewGraph("아메리카노.서빙 가능")
	complete := g.Rule(asRuleFunc(boolPred("complete").Fn)).With(ConstSpec{Name: "추출 완료"})
	low := g.Except(asRuleFunc(boolPred("tempLow").Fn)).With(ConstSpec{Name: "저온"})
	low.Attacks(complete)
	return g
}
