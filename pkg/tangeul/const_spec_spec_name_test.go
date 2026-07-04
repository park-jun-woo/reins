//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestConstSpecSpecName — ConstSpec.SpecName이 Name 문자열을 그대로 반환하는지 검증한다.

package tangeul

import "testing"

// TestConstSpecSpecName: SpecName returns the Name verbatim.
func TestConstSpecSpecName(t *testing.T) {
	for _, name := range []string{"", "서빙 온도", "threshold"} {
		if got := (ConstSpec{Name: name, Value: 1}).SpecName(); got != name {
			t.Fatalf("SpecName() = %q, want %q", got, name)
		}
	}
}
