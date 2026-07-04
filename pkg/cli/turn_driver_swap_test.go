//ff:func feature=cli type=command control=sequence level=error
//ff:what TestTurnDriverSwapIdentity — 드라이버 갈아타기 프롬프트 동일성(README §2 핵심 E2E). 항상 FAIL하는 게이트에서 턴 1을 자동 loop 틱으로 기록하든 수동 submit으로 기록하든, 세션 재로드 후 `next`가 출력하는 턴 2 프롬프트가 서로 바이트 동일하고, 그것이 loop 턴 2에서 계수 백엔드가 실제로 받는 user 문자열과도 바이트 동일함을 고정한다 — 조립 입력이 영속 Log 하나뿐임의 증명.

package cli

import (
	"bytes"
	"io"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnDriverSwapIdentity pins the driver-swap prompt identity (README §2's core E2E):
// with an always-FAIL gate, whether turn 1 is recorded by an automatic loop tick or a
// manual submit, the `next` turn-2 prompt after reloading the session is byte-identical
// across both, and it equals the user string the counting backend actually receives on
// loop turn 2 — proof that the compose input is the persistent Log alone.
func TestTurnDriverSwapIdentity(t *testing.T) {
	// nextTurn2 records turn 1 via record(rt) against a fresh always-FAIL item, then
	// reloads the persisted session and returns the `next` (turn-2) prompt.
	nextTurn2 := func(t *testing.T, record func(rt *turnRuntime, sp string)) string {
		t.Helper()
		it := &quest.Item{Key: "k", State: quest.TODO}
		rt, sp, op := newTurnRT(t, stubDef{}, nil, []*quest.Item{it},
			llm.CallFunc(func(_, _ string) (string, error) { return "bad", nil }))
		record(rt, sp)
		s2, err := loadSession(sp)
		if err != nil {
			t.Fatalf("reload: %v", err)
		}
		rtNext, err := newTurnRuntime(stubDef{}, nil, s2, sp, op, nil)
		if err != nil {
			t.Fatalf("newTurnRuntime: %v", err)
		}
		var out bytes.Buffer
		if err := runTurnNext(rtNext, &out); err != nil {
			t.Fatalf("runTurnNext: %v", err)
		}
		return out.String()
	}

	autoTurn1 := nextTurn2(t, func(rt *turnRuntime, _ string) {
		consec := 0
		if err := rt.runTurnTick(rt.s.NextTODO(), &consec, io.Discard); err != nil {
			t.Fatalf("auto tick: %v", err)
		}
	})
	manualTurn1 := nextTurn2(t, func(rt *turnRuntime, _ string) {
		if err := runTurnSubmit(rt, "k", []byte("bad"), io.Discard); err != nil {
			t.Fatalf("manual submit: %v", err)
		}
	})
	if autoTurn1 != manualTurn1 {
		t.Fatalf("driver-swap mismatch:\n auto→next = %q\n manual→next = %q", autoTurn1, manualTurn1)
	}

	// The loop turn-2 backend receives exactly the turn-2 prompt (minus next's newline).
	var users []string
	backend := llm.CallFunc(func(_, user string) (string, error) { users = append(users, user); return "bad", nil })
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, backend)
	consec := 0
	if err := rt.runTurnTick(it, &consec, io.Discard); err != nil { // turn 1
		t.Fatalf("loop turn 1: %v", err)
	}
	if err := rt.runTurnTick(it, &consec, io.Discard); err != nil { // turn 2
		t.Fatalf("loop turn 2: %v", err)
	}
	if len(users) < 2 {
		t.Fatalf("backend received %d prompts, want >= 2", len(users))
	}
	if users[1]+"\n" != autoTurn1 {
		t.Fatalf("loop turn-2 user string != next turn-2 prompt:\n loop = %q\n next = %q", users[1]+"\n", autoTurn1)
	}
}
