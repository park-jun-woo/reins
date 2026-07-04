//ff:func feature=cli type=helper control=sequence
//ff:what NewQuestCmd가 Options.Loop이 설정되면 loop 서브커맨드를 붙이고, nil이면 붙이지 않는지 검증한다.

package cli

import "testing"

// TestNewQuestCmdLoopAttached: a non-nil Options.Loop attaches the loop subcommand;
// a nil one leaves it off (backward-compatible).
func TestNewQuestCmdLoopAttached(t *testing.T) {
	hasLoop := func(opts Options) bool {
		cmd := NewQuestCmd("stub", stubDef{}, opts)
		for _, c := range cmd.Commands() {
			if c.Name() == "loop" {
				return true
			}
		}
		return false
	}
	if !hasLoop(Options{Loop: &LoopOptions{}}) {
		t.Fatal("Options.Loop set: loop subcommand missing")
	}
	if hasLoop(Options{}) {
		t.Fatal("Options.Loop nil: loop subcommand unexpectedly attached")
	}
}
