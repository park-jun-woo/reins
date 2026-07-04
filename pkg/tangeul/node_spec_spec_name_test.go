//ff:func feature=tangeul type=helper control=sequence
//ff:what TestNodeSpecSpecName — nodeSpec.SpecName이 "케이스.노드" 결합 문자열을 반환하는지 검증한다.

package tangeul

import "testing"

// TestNodeSpecSpecName: SpecName joins Case and Node with a dot.
func TestNodeSpecSpecName(t *testing.T) {
	if got := (nodeSpec{Case: "서빙 가능", Node: "저온"}).SpecName(); got != "서빙 가능.저온" {
		t.Fatalf("SpecName() = %q, want 서빙 가능.저온", got)
	}
	if got := (nodeSpec{}).SpecName(); got != "." {
		t.Fatalf("zero SpecName() = %q, want .", got)
	}
}
