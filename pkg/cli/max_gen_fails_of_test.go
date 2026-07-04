//ff:func feature=cli type=helper control=sequence
//ff:what TestMaxGenFailsOf — 차단기 한도 조달 삼분기(nil opts→기본, 0 이하→기본, 양수→그 값)를 고정한다.

package cli

import "testing"

// TestMaxGenFailsOf pins the three breaker-limit branches: a nil opts and a
// non-positive MaxGenFails fall back to defaultMaxGenFails, a positive value wins.
func TestMaxGenFailsOf(t *testing.T) {
	if got := maxGenFailsOf(nil); got != defaultMaxGenFails {
		t.Fatalf("maxGenFailsOf(nil) = %d, want %d", got, defaultMaxGenFails)
	}
	if got := maxGenFailsOf(&LoopOptions{}); got != defaultMaxGenFails {
		t.Fatalf("maxGenFailsOf(zero) = %d, want %d", got, defaultMaxGenFails)
	}
	if got := maxGenFailsOf(&LoopOptions{MaxGenFails: 5}); got != 5 {
		t.Fatalf("maxGenFailsOf(5) = %d, want 5", got)
	}
}
