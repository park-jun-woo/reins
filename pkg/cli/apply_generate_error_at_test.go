//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestApplyGenerateErrorAt — 생성 에러 기록의 4분기 고정. (a) 정상: Kind=generate-error Attempt 기록·Tries 불변·TODO 유지·세션 저장 (b) Save 실패 전파 (c) newJSONLSink 실패 전파(세션은 이미 저장) (d) exportAndSave(Emit) 실패 전파. 영속화 실패는 침묵 금지.

package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestApplyGenerateErrorAt pins the four branches of recording a generation error:
// the happy path stamps a Kind=generate-error Attempt (no try consumed, item stays
// TODO) and saves the session; a Save failure, a sink-open failure, and an export
// Emit failure each propagate — a persistence failure must never be silent.
func TestApplyGenerateErrorAt(t *testing.T) {
	v := quest.Verdict{Outcome: quest.OutFail, RootCause: "backend-error",
		Facts: []quest.Fact{{Rule: "backend-error", Where: "backend.Complete", Actual: "boom"}}}

	t.Run("a: happy path — gen-error logged, no try consumed, session saved", func(t *testing.T) {
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		s := quest.New()
		it := &quest.Item{Key: "a", State: quest.TODO}
		s.Items = append(s.Items, it)

		if err := applyGenerateErrorAt(s, it, v, filepath.Join(dir, "out.jsonl"), session); err != nil {
			t.Fatalf("applyGenerateErrorAt: %v", err)
		}
		if it.Tries != 0 || it.State != quest.TODO {
			t.Fatalf("Tries=%d State=%q, want 0/TODO (generation errors consume no try)", it.Tries, it.State)
		}
		if len(it.Log) != 1 || it.Log[0].Kind != quest.KindGenerateError {
			t.Fatalf("Log = %+v, want one generate-error Attempt", it.Log)
		}
		if _, err := os.Stat(session); err != nil {
			t.Fatalf("session not saved: %v", err)
		}
	})

	t.Run("b: Save error propagates", func(t *testing.T) {
		dir := t.TempDir()
		badParent := filepath.Join(dir, "afile")
		if err := os.WriteFile(badParent, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		session := filepath.Join(badParent, "nested", "session.json")
		s := quest.New()
		it := &quest.Item{Key: "a", State: quest.TODO}
		s.Items = append(s.Items, it)

		if err := applyGenerateErrorAt(s, it, v, filepath.Join(dir, "out.jsonl"), session); err == nil {
			t.Fatal("err = nil, want Save error to propagate")
		}
	})

	t.Run("c: sink-open error propagates after the session saved", func(t *testing.T) {
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		badParent := filepath.Join(dir, "afile")
		if err := os.WriteFile(badParent, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(badParent, "nested", "out.jsonl")
		s := quest.New()
		it := &quest.Item{Key: "a", State: quest.TODO}
		s.Items = append(s.Items, it)

		if err := applyGenerateErrorAt(s, it, v, out, session); err == nil {
			t.Fatal("err = nil, want newJSONLSink error to propagate")
		}
		if _, err := os.Stat(session); err != nil {
			t.Fatalf("session should have been saved before the sink error: %v", err)
		}
	})

	t.Run("d: export Emit error propagates", func(t *testing.T) {
		dir := t.TempDir()
		session := filepath.Join(dir, "session.json")
		out := filepath.Join(dir, "outdir")
		if err := os.Mkdir(out, 0o755); err != nil {
			t.Fatal(err)
		}
		s := quest.New()
		it := &quest.Item{Key: "a", State: quest.TODO}
		// A terminal, un-emitted sibling makes Export attempt an Emit (the gen-error
		// item itself stays TODO, so it alone would never reach the sink).
		done := &quest.Item{Key: "b", State: quest.PASS}
		s.Items = append(s.Items, it, done)

		if err := applyGenerateErrorAt(s, it, v, out, session); err == nil {
			t.Fatal("err = nil, want exportAndSave (Emit) error to propagate")
		}
	})
}
