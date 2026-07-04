//ff:func feature=quest type=helper control=sequence
//ff:what TestApplyGenerateError — 생성 에러 기록의 규약(결정 2). ApplyGenerateError는 Kind=KindGenerateError Attempt를 적재하되 Tries를 올리지 않고 잠그지 않아 아이템이 TODO로 남음을 단언한다. try 계수 골든: FAIL→생성 에러→FAIL 시퀀스 후 Tries==2, len(Log)==3 — 게이트 FAIL만 try를 센다.

package quest

import "testing"

// TestApplyGenerateError pins the generation-error recording contract (decision 2) and
// the try-counting golden.
func TestApplyGenerateError(t *testing.T) {
	t.Run("records a generate-error Attempt without consuming a try or locking", func(t *testing.T) {
		it := &Item{Key: "x", State: TODO}
		v := Verdict{Outcome: OutFail, RootCause: "backend-error",
			Facts: []Fact{{Rule: "backend-error", Where: "backend.Complete", Actual: "boom"}}}
		ApplyGenerateError(it, v, "now")

		if it.Tries != 0 {
			t.Fatalf("Tries = %d, want 0 (generation error consumes no try)", it.Tries)
		}
		if it.State != TODO {
			t.Fatalf("state = %s, want TODO (no lock on a generation error)", it.State)
		}
		if len(it.Log) != 1 {
			t.Fatalf("Log has %d attempts, want 1", len(it.Log))
		}
		a := it.Log[0]
		if a.Kind != KindGenerateError {
			t.Fatalf("kind = %q, want %q", a.Kind, KindGenerateError)
		}
		if a.Try != 1 {
			t.Fatalf("Try = %d, want 1 (the in-progress try coordinate it.Tries+1)", a.Try)
		}
		if a.RootCause != "backend-error" {
			t.Fatalf("RootCause = %q, want %q", a.RootCause, "backend-error")
		}
	})

	t.Run("try-counting golden: FAIL→generate-error→FAIL yields Tries=2, len(Log)=3", func(t *testing.T) {
		it := &Item{Key: "x", State: TODO}
		Apply(it, Verdict{Outcome: OutFail, RootCause: "fmt"}, "now") // try 1
		ApplyGenerateError(it, Verdict{Outcome: OutFail, RootCause: "backend-error"}, "now")
		Apply(it, Verdict{Outcome: OutFail, RootCause: "fmt"}, "now") // try 2

		if it.Tries != 2 {
			t.Fatalf("Tries = %d, want 2 (only gate FAILs count)", it.Tries)
		}
		if len(it.Log) != 3 {
			t.Fatalf("len(Log) = %d, want 3 (two FAILs + one generate-error)", len(it.Log))
		}
		if it.Log[1].Kind != KindGenerateError {
			t.Fatalf("middle attempt kind = %q, want %q", it.Log[1].Kind, KindGenerateError)
		}
	})
}
