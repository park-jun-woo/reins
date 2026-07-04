//ff:func feature=cli type=command control=sequence level=error
//ff:what TestEscalatedFromLog — 승격 상태의 Log 파생·영속 검증(결정 3). EscalateOn RootCause를 가진 FAIL이 Log에 있으면 true, 없으면 false. 세션을 Save→Load해도(영속 필드 없이 Log만) 재로드 후 여전히 true라 Escalate 백엔드가 선택된다 — 중단·재시작을 가로질러 승격이 유지됨을 세션 JSON에 escalated 필드가 없음과 함께 고정한다.

package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestEscalatedFromLog pins the Log-derived, restart-tolerant escalation latch
// (decision 3): true iff a prior Attempt carries a RootCause in escalateOn, with no
// persistent Item field. A Save→Load round-trip keeps it true (the Log alone carries
// it), and the session JSON has no "escalated" field.
func TestEscalatedFromLog(t *testing.T) {
	escalateOn := escalateRootCauses([]string{"not-bad"})

	t.Run("no matching RootCause — not escalated", func(t *testing.T) {
		it := &quest.Item{Key: "a", Log: []quest.Attempt{{Outcome: "FAIL", RootCause: "fmt"}}}
		if escalatedFromLog(it, escalateOn) {
			t.Fatal("escalatedFromLog = true, want false (RootCause \"fmt\" not in EscalateOn)")
		}
	})

	t.Run("matching RootCause — escalated", func(t *testing.T) {
		it := &quest.Item{Key: "a", Log: []quest.Attempt{{Outcome: "FAIL", RootCause: "not-bad"}}}
		if !escalatedFromLog(it, escalateOn) {
			t.Fatal("escalatedFromLog = false, want true (RootCause \"not-bad\" in EscalateOn)")
		}
	})

	t.Run("Save→Load preserves derivation with no persistent field", func(t *testing.T) {
		dir := t.TempDir()
		path := dir + "/session.json"
		s := quest.New()
		s.Items = append(s.Items, &quest.Item{Key: "a", State: quest.TODO,
			Log: []quest.Attempt{{Try: 1, Outcome: "FAIL", RootCause: "not-bad"}}})
		if err := s.Save(path); err != nil {
			t.Fatalf("save: %v", err)
		}

		// The persistence is Log-only: no "escalated" field leaked into the JSON.
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		if strings.Contains(strings.ToLower(string(raw)), "escalat") {
			t.Fatalf("session JSON carries an escalation field, want Log-only derivation: %s", raw)
		}

		loaded, err := loadSession(path)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		li, err := loaded.Find("a")
		if err != nil {
			t.Fatalf("find: %v", err)
		}
		if !escalatedFromLog(li, escalateOn) {
			t.Fatal("escalatedFromLog(reloaded) = false, want true (escalation survives restart via the Log)")
		}
	})
}
