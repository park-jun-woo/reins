//ff:func feature=tangeul type=helper control=sequence
//ff:what TestBindOf — 노드 이름 선형 탐색 2분기 고정: 있는 이름(앞 원소를 지나 둘째 적중)은 (바인딩, true), 없는 이름은 (zero, false).

package tangeul

import "testing"

// TestBindOf: a present name (matched past a non-matching first element)
// returns its binding with true; an absent name returns (zero, false).
func TestBindOf(t *testing.T) {
	rt := &caseRT{binds: []NodeBind{{Name: "갑", ID: "a"}, {Name: "을", ID: "b"}}}
	if b, ok := bindOf(rt, "을"); !ok || b.ID != "b" {
		t.Fatalf("bindOf(을) = (%+v, %v), want (ID b, true)", b, ok)
	}
	if b, ok := bindOf(rt, "없음"); ok || b.ID != "" {
		t.Fatalf("bindOf(없음) = (%+v, %v), want (zero, false)", b, ok)
	}
}
