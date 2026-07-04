//ff:func feature=tangeul type=helper control=sequence
//ff:what TestConstSpecValidate — ConstSpec.Validate가 항상 nil(문서 파서가 이미 검증)을 반환하는지 검증한다.

package tangeul

import "testing"

// TestConstSpecValidate: Validate always returns nil (the document parser has
// already validated the literal).
func TestConstSpecValidate(t *testing.T) {
	if err := (ConstSpec{}).Validate(); err != nil {
		t.Fatalf("zero ConstSpec: Validate = %v, want nil", err)
	}
	if err := (ConstSpec{Name: "임계", Value: 650}).Validate(); err != nil {
		t.Fatalf("populated ConstSpec: Validate = %v, want nil", err)
	}
}
