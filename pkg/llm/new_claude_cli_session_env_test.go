//ff:func feature=llm type=adapter control=sequence
//ff:what TestNewClaudeCLISessionEnv — newClaudeCLI가 REINS_CLAUDE_SESSION=continue면 Session을 Continue로, 그 외 값이면 무상태(기본) Session으로 두는지 검증. 무서브프로세스.

package llm

import "testing"

// TestNewClaudeCLISessionEnv: REINS_CLAUDE_SESSION=continue selects the Continue
// session mode; any other value leaves the stateless default.
func TestNewClaudeCLISessionEnv(t *testing.T) {
	t.Setenv("REINS_CLAUDE_SESSION", "continue")
	if c := newClaudeCLI("opus"); c.Session.Kind != Continue {
		t.Fatalf("Session.Kind = %v, want Continue", c.Session.Kind)
	}
	t.Setenv("REINS_CLAUDE_SESSION", "other")
	if c := newClaudeCLI("opus"); c.Session.Kind == Continue {
		t.Fatal("Session.Kind = Continue, want the stateless default for a non-continue value")
	}
}
