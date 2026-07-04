//ff:func feature=tangeul type=helper control=sequence
//ff:what TestDocInternals — Doc.Internals가 AST의 내부(tangl:내부) 목록을 그대로 노출하는지 커피 픽스처로 검증한다.

package tangeul

import "testing"

// TestDocInternals: Internals exposes the AST's internal (tangl:내부) entries
// verbatim.
func TestDocInternals(t *testing.T) {
	d, _ := loadCoffee(t)
	got := d.Internals()
	if len(got) != len(d.AST.Internals) {
		t.Fatalf("Internals len = %d, want %d", len(got), len(d.AST.Internals))
	}
	if len(got) == 0 {
		t.Fatal("coffee fixture should declare at least one internal")
	}
}
