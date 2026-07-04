//ff:func feature=tangeul type=helper control=sequence
//ff:what SpecName — "케이스.노드" 식별자를 반환한다(toulmin ruleID 유일화에 쓰임).

package tangeul

// SpecName returns the "case.node" identifier used to keep the ruleID distinct.
func (s nodeSpec) SpecName() string { return s.Case + "." + s.Node }
