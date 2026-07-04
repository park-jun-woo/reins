//ff:func feature=tangeul type=helper control=sequence
//ff:what TestSprintOr — any→문자열 환원 2분기 고정: nil은 "", 그 외는 fmt.Sprint(42→"42").

package tangeul

import "testing"

// TestSprintOr: nil reduces to "" and any other value to its fmt.Sprint form.
func TestSprintOr(t *testing.T) {
	if got := sprintOr(nil); got != "" {
		t.Fatalf("sprintOr(nil) = %q, want empty", got)
	}
	if got := sprintOr(42); got != "42" {
		t.Fatalf("sprintOr(42) = %q, want 42", got)
	}
}
