//ff:func feature=cli type=helper control=sequence
//ff:what TestComposeSystemFallbackUsed — 빈 전역·빈 코칭일 때 fallback이 tomun 기본 가이던스("deterministic gate")를 담는지 검증.

package cli

import (
	"strings"
	"testing"
)

// TestComposeSystemFallbackUsed: the fallback contains the canonical tomun guidance.
func TestComposeSystemFallbackUsed(t *testing.T) {
	got := composeSystem("", "")
	if !strings.Contains(got, "deterministic gate") {
		t.Fatalf("fallback = %q, want generic tomun prompt", got)
	}
}
