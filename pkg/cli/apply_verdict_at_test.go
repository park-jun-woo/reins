//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestApplyVerdictAt — 래칫·영속화 코어 사분기(정상→ApplyN+Save+Export, Save 실패, sink 생성 실패, Export 실패)를 고정한다.

package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestApplyVerdictAt pins the ratchet-and-persist core: the happy path applies the
// verdict at the injected instant and persists, while a session-save failure, a sink
// creation failure, and an export failure each surface as errors.
func TestApplyVerdictAt(t *testing.T) {
	dir := t.TempDir()
	sp := filepath.Join(dir, "session.json")
	it := &quest.Item{Key: "k", State: quest.TODO}
	s := &quest.Session{Version: 1, Items: []*quest.Item{it}}
	v := quest.Verdict{Outcome: quest.OutPass}
	err := applyVerdictAt(s, it, v, "2026-01-02T03:04:05Z", 3, filepath.Join(dir, "out.jsonl"), sp)
	if err != nil || it.State != quest.PASS || it.CollectedAt != "2026-01-02T03:04:05Z" {
		t.Fatalf("happy = %v item=%s at %q, want nil/PASS at the injected instant", err, it.State, it.CollectedAt)
	}

	it2 := &quest.Item{Key: "k", State: quest.TODO}
	s2 := &quest.Session{Version: 1, Items: []*quest.Item{it2}}
	if err := applyVerdictAt(s2, it2, v, "t", 3, filepath.Join(dir, "o.jsonl"), dir); err == nil {
		t.Fatal("save to a directory path = nil error, want a save failure")
	}

	file := filepath.Join(dir, "plain.txt")
	if werr := os.WriteFile(file, []byte("x"), 0o644); werr != nil {
		t.Fatalf("write plain file: %v", werr)
	}
	it3 := &quest.Item{Key: "k", State: quest.TODO}
	s3 := &quest.Session{Version: 1, Items: []*quest.Item{it3}}
	if err := applyVerdictAt(s3, it3, v, "t", 3, filepath.Join(file, "out.jsonl"), sp); err == nil {
		t.Fatal("sink under a plain file = nil error, want a sink creation failure")
	}

	it4 := &quest.Item{Key: "k", State: quest.TODO}
	s4 := &quest.Session{Version: 1, Items: []*quest.Item{it4}}
	if err := applyVerdictAt(s4, it4, v, "t", 3, t.TempDir(), sp); err == nil {
		t.Fatal("export to a directory sink = nil error, want an export failure")
	}
}
