//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestErrAt — errAt이 "path:line: message" 형태로 포맷 인자까지 전개한 에러를 만드는지 검증한다.

package tangeul

import "testing"

// TestErrAt: errAt formats "path:line: message" with the format args expanded.
func TestErrAt(t *testing.T) {
	err := errAt("doc.md", 7, "unregistered %s %q", "predicate", "isAuto")
	if err == nil {
		t.Fatal("errAt returned nil")
	}
	want := `doc.md:7: unregistered predicate "isAuto"`
	if err.Error() != want {
		t.Fatalf("err = %q, want %q", err.Error(), want)
	}
}
