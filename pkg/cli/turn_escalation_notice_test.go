//ff:func feature=cli type=helper control=sequence
//ff:what TestNoteEscalation — rt.noteEscalation의 1회 안내 출력(Phase003 §4)을 전 분기 고정한다. opts nil·Escalate nil은 무동작, 전이 아닌 Log(빈 Log·이미 승격된 Log)는 침묵, 마지막 Attempt에서 파생값이 false→true로 전이한 턴에만 "↑ escalating <key>"를 낸다 — 재시작해도 같은 Log면 같은 출력(무중복).

package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNoteEscalation pins every branch of rt.noteEscalation's once-only notice (Phase003
// §4): nil opts and nil Escalate are no-ops, a non-transition Log (empty, or already
// escalated before the last Attempt) stays silent, and only the turn whose last Attempt
// flips the derived value false→true prints "↑ escalating <key>" — the same Log yields
// the same output after a restart, so there is no duplicate.
func TestNoteEscalation(t *testing.T) {
	escalate := llm.CallFunc(func(system, user string) (string, error) { return "good", nil })
	transition := &quest.Item{Key: "a", Log: []quest.Attempt{
		{Try: 1, Outcome: string(quest.OutFail), RootCause: "not-bad"},
	}}
	notice := func(t *testing.T, rt *turnRuntime, it *quest.Item) string {
		t.Helper()
		var out bytes.Buffer
		rt.noteEscalation(it, &out)
		return out.String()
	}

	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{{Key: "a", State: quest.TODO}}, nil)
	if got := notice(t, rt, transition); got != "" {
		t.Fatalf("nil opts printed %q, want silence", got)
	}

	rt.opts = &LoopOptions{EscalateOn: []string{"not-bad"}} // Escalate nil ⇒ no-op
	if got := notice(t, rt, transition); got != "" {
		t.Fatalf("nil Escalate printed %q, want silence", got)
	}

	rt.opts = &LoopOptions{Escalate: escalate, EscalateOn: []string{"not-bad"}}
	if got := notice(t, rt, &quest.Item{Key: "a"}); got != "" {
		t.Fatalf("empty Log printed %q, want silence (no transition)", got)
	}
	if got := notice(t, rt, transition); !strings.Contains(got, "↑ escalating a") {
		t.Fatalf("transition turn printed %q, want the escalation notice", got)
	}
	already := &quest.Item{Key: "a", Log: []quest.Attempt{
		{Try: 1, Outcome: string(quest.OutFail), RootCause: "not-bad"},
		{Try: 2, Outcome: string(quest.OutFail), RootCause: "other"},
	}}
	if got := notice(t, rt, already); got != "" {
		t.Fatalf("already-escalated Log printed %q, want silence (notice fires once)", got)
	}
}
