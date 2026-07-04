//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what bindOf — 케이스의 노드 바인딩을 노드 이름으로 되찾는다(문서 순서 선형 탐색). 없으면 (zero, false). collectSupersededEvents가 `배제한다` 간선의 노드 이름을 바인딩(Short·ID)으로 잇는 데 쓴다.

package tangeul

// bindOf returns the case's node binding for the given node name (a linear scan in
// document order), or (zero, false) if absent. collectSupersededEvents uses it to map
// an `excludes` edge's node names to their bindings (Short/ID).
func bindOf(rt *caseRT, name string) (NodeBind, bool) {
	for _, b := range rt.binds {
		if b.Name == name {
			return b, true
		}
	}
	return NodeBind{}, false
}
