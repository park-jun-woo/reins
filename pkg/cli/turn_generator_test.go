//ff:func feature=cli type=helper control=sequence
//ff:what TestTurnGenerator — rt.generator의 Log 파생 백엔드 선택(결정 3)을 전 분기 고정한다. opts nil·Escalate nil·item nil·EscalateOn 밖 RootCause는 전부 기본 backend, EscalateOn RootCause가 Log에 있을 때만 Escalate. 영속 래치 없이 같은 Log → 같은 선택(재시작 내성)을 재호출로 확인한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnGenerator pins every branch of rt.generator's Log-derived backend selection
// (decision 3): a nil opts, a nil Escalate, a nil item, and a RootCause outside EscalateOn
// all keep the primary backend; only an EscalateOn RootCause in the Log picks Escalate.
// Calling it again on the same Log returns the same choice — the persistent-latch-free
// restart tolerance.
func TestTurnGenerator(t *testing.T) {
	primary := llm.CallFunc(func(system, user string) (string, error) { return "primary", nil })
	escalate := llm.CallFunc(func(system, user string) (string, error) { return "escalate", nil })
	name := func(t *testing.T, b llm.Backend) string {
		t.Helper()
		out, err := b.Complete("", "")
		if err != nil {
			t.Fatalf("backend: %v", err)
		}
		return out
	}
	escalated := &quest.Item{Key: "a", Log: []quest.Attempt{
		{Try: 1, Outcome: string(quest.OutFail), RootCause: "not-bad"},
	}}

	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{{Key: "a", State: quest.TODO}}, primary)
	if got := name(t, rt.generator(escalated)); got != "primary" {
		t.Fatalf("nil opts picked %q, want primary", got)
	}

	rt.opts = &LoopOptions{EscalateOn: []string{"not-bad"}} // Escalate nil ⇒ never escalate
	if got := name(t, rt.generator(escalated)); got != "primary" {
		t.Fatalf("nil Escalate picked %q, want primary", got)
	}

	rt.opts = &LoopOptions{Escalate: escalate, EscalateOn: []string{"not-bad"}}
	if got := name(t, rt.generator(nil)); got != "primary" {
		t.Fatalf("nil item picked %q, want primary", got)
	}
	clean := &quest.Item{Key: "a", Log: []quest.Attempt{
		{Try: 1, Outcome: string(quest.OutFail), RootCause: "other-rule"},
	}}
	if got := name(t, rt.generator(clean)); got != "primary" {
		t.Fatalf("RootCause outside EscalateOn picked %q, want primary", got)
	}
	if got := name(t, rt.generator(escalated)); got != "escalate" {
		t.Fatalf("EscalateOn RootCause picked %q, want escalate", got)
	}
	if got := name(t, rt.generator(escalated)); got != "escalate" {
		t.Fatalf("same Log re-derived %q, want the same escalate choice", got)
	}
}
