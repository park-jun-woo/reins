//ff:func feature=cli type=command control=sequence level=error
//ff:what TestTurnLoopEscalate — 턴 루프의 능력-한계 승격 검증(삭제된 run_loop_item_escalate의 이관). primary가 EscalateOn RootCause로 FAIL하면 다음 틱부터 rt.generator가 Log 파생으로 Escalate 백엔드를 골라(그게 PASS로 수렴) "↑ escalating" 안내를 1회 내고, RootCause가 EscalateOn 밖이면 승격 없이 primary만 MaxTries만큼 호출돼 DONE으로 소진한다. 승격 상태는 영속 필드 없이 매 틱 Log에서 파생된다(결정 3).

package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnLoopEscalate pins the turn loop's capability-bound escalation (migrated from the
// deleted run_loop_item_escalate test). When the primary FAILs on an EscalateOn RootCause,
// rt.generator derives the stronger Escalate backend from the Log for the next tick (which
// converges to PASS) and the "↑ escalating" notice prints once; a RootCause outside
// EscalateOn never escalates, so the primary is called MaxTries times and the item exhausts
// to DONE. The escalation state is derived from the Log each tick, with no persistent field.
func TestTurnLoopEscalate(t *testing.T) {
	// stubDef's FAIL rule has ID "not-bad", so a "bad" submission FAILs with RootCause
	// "not-bad" — the escalation trigger.
	t.Run("capability-bound FAIL promotes to Escalate backend", func(t *testing.T) {
		primaryCalls, escalateCalls := 0, 0
		primary := llm.CallFunc(func(system, user string) (string, error) {
			primaryCalls++
			return "bad", nil // FAIL with RootCause "not-bad"
		})
		escalate := llm.CallFunc(func(system, user string) (string, error) {
			escalateCalls++
			return "good", nil // the stronger backend converges
		})
		opts := &LoopOptions{Escalate: escalate, EscalateOn: []string{"not-bad"}}
		it := &quest.Item{Key: "a", State: quest.TODO}
		rt, _, _ := newTurnRT(t, stubDef{}, opts, []*quest.Item{it}, primary)

		var out bytes.Buffer
		if err := runTurnLoop(rt, 0, &out); err != nil {
			t.Fatalf("runTurnLoop: %v", err)
		}
		if it.State != quest.PASS {
			t.Fatalf("state = %q, want PASS after escalation", it.State)
		}
		if primaryCalls != 1 {
			t.Fatalf("primary called %d times, want 1 (one FAIL then escalate)", primaryCalls)
		}
		if escalateCalls != 1 {
			t.Fatalf("escalate called %d times, want 1 (the residual only)", escalateCalls)
		}
		if !strings.Contains(out.String(), "↑ escalating a") {
			t.Fatalf("output = %q, want the escalation notice once", out.String())
		}
	})

	t.Run("RootCause outside EscalateOn never escalates", func(t *testing.T) {
		primaryCalls, escalateCalls := 0, 0
		primary := llm.CallFunc(func(system, user string) (string, error) {
			primaryCalls++
			return "bad", nil // always FAIL on the primary
		})
		escalate := llm.CallFunc(func(system, user string) (string, error) {
			escalateCalls++
			return "good", nil
		})
		opts := &LoopOptions{Escalate: escalate, EscalateOn: []string{"some-other-rule"}}
		it := &quest.Item{Key: "a", State: quest.TODO}
		rt, _, _ := newTurnRT(t, stubDef{}, opts, []*quest.Item{it}, primary)

		var out bytes.Buffer
		if err := runTurnLoop(rt, 0, &out); err != nil {
			t.Fatalf("runTurnLoop: %v", err)
		}
		if escalateCalls != 0 {
			t.Fatalf("escalate called %d times, want 0 (RootCause not in EscalateOn)", escalateCalls)
		}
		if primaryCalls != quest.MaxTries {
			t.Fatalf("primary called %d times, want MaxTries=%d", primaryCalls, quest.MaxTries)
		}
		if it.State != quest.DONE {
			t.Fatalf("state = %q, want DONE (exhausted on primary)", it.State)
		}
	})
}
