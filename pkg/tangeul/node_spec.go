//ff:type feature=tangeul type=model
//ff:what nodeSpec — 노드별 고유 toulmin ruleID를 강제하는 식별 Spec(pkg/graph의 idSpec 패턴). 같은 registry 술어 fn을 두 노드가 쓰거나 bare 규칙이 alwaysActive를 공유하면 funcID가 충돌하므로(toulmin ruleID = funcID#specs), Case+Node를 Spec으로 실어 분리한다.

package tangeul

// nodeSpec forces a unique toulmin ruleID per case node (the pkg/graph idSpec
// pattern). Two nodes that register the same registry predicate fn — or bare
// rules that all share alwaysActive — would collide on funcID (toulmin ruleID =
// funcID#specs); carrying the node's Case+Node as a spec disambiguates each rule.
type nodeSpec struct {
	Case string
	Node string
}
