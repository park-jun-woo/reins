//ff:func feature=cli type=helper control=sequence
//ff:what TestLoopSystem — LoopOptions.System nil-safe 읽기 고정. opts nil→""(composeSystem 기본 프롬프트 폴백), 비-nil→opts.System 그대로.

package cli

import "testing"

// TestLoopSystem pins the nil-safe read of LoopOptions.System: nil opts yields "" (so
// composeSystem falls back to the generic system prompt), non-nil yields opts.System.
func TestLoopSystem(t *testing.T) {
	if got := loopSystem(nil); got != "" {
		t.Fatalf("loopSystem(nil) = %q, want \"\"", got)
	}
	if got := loopSystem(&LoopOptions{System: "SYS"}); got != "SYS" {
		t.Fatalf("loopSystem(opts) = %q, want \"SYS\"", got)
	}
}
