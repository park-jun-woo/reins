//ff:func feature=cli type=command control=sequence level=error
//ff:what TestComposeFromLogRestart — 재시작 등가성. FAIL 1회를 기록한 세션을 Save→Load한 뒤의 composeFromLog 결과가 Save 없이 이어간 in-memory 결과와 바이트 동일함을 단언한다 — 조립 입력이 오직 영속 Log이고 in-memory 상태는 조립에 기여하지 않음의 증명(README §2).

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestComposeFromLogRestart proves in-memory state does not contribute to assembly: a
// session with one recorded FAIL, composed after Save→Load, is byte-identical to
// composing the in-memory item directly (README §2 — assembly input is only the Log).
func TestComposeFromLogRestart(t *testing.T) {
	opts := &LoopOptions{System: "SYS", RuleSystem: map[string]string{"not-bad": "COACH"}}
	fail := quest.Attempt{Try: 1, Outcome: "FAIL", RootCause: "fmt",
		Facts: []quest.Fact{{Rule: "fmt", Where: "body", Expected: "good", Actual: "bad"}}}

	dir := t.TempDir()
	path := dir + "/session.json"
	s := quest.New()
	it := &quest.Item{Key: "a", State: quest.TODO, Log: []quest.Attempt{fail}}
	s.Items = append(s.Items, it)
	if err := s.Save(path); err != nil {
		t.Fatalf("save: %v", err)
	}

	sysM, promptM, err := composeFromLog(stubDef{}, opts, s, it)
	if err != nil {
		t.Fatalf("composeFromLog(in-memory): %v", err)
	}

	loaded, err := loadSession(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	li, err := loaded.Find("a")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	sysL, promptL, err := composeFromLog(stubDef{}, opts, loaded, li)
	if err != nil {
		t.Fatalf("composeFromLog(loaded): %v", err)
	}

	if sysL != sysM || promptL != promptM {
		t.Fatalf("restart differs: loaded (%q,%q) vs in-memory (%q,%q)", sysL, promptL, sysM, promptM)
	}
}
