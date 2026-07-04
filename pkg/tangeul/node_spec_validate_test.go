//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestNodeSpecValidate — 빈 노드명은 거부(error), 채워진 노드명은 통과(nil)를 검증한다.

package tangeul

import "testing"

// TestNodeSpecValidate: an empty node name is rejected; a populated one passes.
func TestNodeSpecValidate(t *testing.T) {
	if err := (nodeSpec{Case: "케이스"}).Validate(); err == nil {
		t.Fatal("empty node name: want error, got nil")
	}
	if err := (nodeSpec{Case: "케이스", Node: "유효"}).Validate(); err != nil {
		t.Fatalf("populated node name: Validate = %v, want nil", err)
	}
}
