//ff:func feature=quest type=helper control=sequence level=error
//ff:what TestAttemptLegacyDecode — 하위 호환. 새 필드(kind/root_cause/facts/feedback)가 없는 구 스키마 세션 JSON을 Load하면 그 Attempt는 zero value로 디코드되어 판정 턴(Kind=="")으로 읽히고, Verdict() 역변환도 Outcome만 살아 있는 Verdict를 낸다 — 구 세션이 그대로 로드됨을 고정한다.

package quest

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAttemptLegacyDecode: an old-schema session JSON — a Log entry with only
// try/outcome/reason and none of the additive fields — loads with those fields at their
// zero values, so it reads as a judged turn (Kind=="") and Verdict() reconstructs a
// Verdict carrying only the Outcome. Pre-Phase003 sessions load unchanged.
func TestAttemptLegacyDecode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.json")
	const legacy = `{"version":1,"items":[{"key":"a","state":"TODO","tries":1,` +
		`"log":[{"try":1,"outcome":"FAIL","reason":"body (expected good, got bad)"}]}]}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}

	s, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	it, err := s.Find("a")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(it.Log) != 1 {
		t.Fatalf("Log has %d attempts, want 1", len(it.Log))
	}
	a := it.Log[0]
	if a.Kind != "" || a.RootCause != "" || a.Facts != nil || a.Feedback != "" {
		t.Fatalf("legacy Attempt did not decode to zero values: %+v", a)
	}
	if a.Outcome != "FAIL" {
		t.Fatalf("Outcome = %q, want FAIL (existing field preserved)", a.Outcome)
	}
	if v := a.Verdict(); v.Outcome != OutFail || v.RootCause != "" || v.Facts != nil {
		t.Fatalf("Verdict() = %+v, want only Outcome=FAIL", v)
	}
}
