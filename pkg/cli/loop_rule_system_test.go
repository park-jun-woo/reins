//ff:func feature=cli type=helper control=sequence
//ff:what TestLoopRuleSystem — LoopOptions.RuleSystem nil-safe 읽기 고정. opts nil→nil 맵(인덱싱은 ""라 코칭 미부착), 비-nil→opts.RuleSystem 그대로.

package cli

import "testing"

// TestLoopRuleSystem pins the nil-safe read of LoopOptions.RuleSystem: nil opts yields
// a nil map (indexing it is "", so no coaching is appended), non-nil returns the map.
func TestLoopRuleSystem(t *testing.T) {
	if got := loopRuleSystem(nil); got != nil {
		t.Fatalf("loopRuleSystem(nil) = %v, want nil map", got)
	}
	if got := loopRuleSystem(nil)["any"]; got != "" {
		t.Fatalf("nil map index = %q, want \"\" (no coaching)", got)
	}
	rs := map[string]string{"fmt": "COACH"}
	got := loopRuleSystem(&LoopOptions{RuleSystem: rs})
	if got["fmt"] != "COACH" {
		t.Fatalf("loopRuleSystem(opts)[fmt] = %q, want \"COACH\"", got["fmt"])
	}
}
