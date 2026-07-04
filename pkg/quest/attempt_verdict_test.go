//ff:func feature=quest type=helper control=sequence
//ff:what TestAttemptVerdict — Attempt.Verdict() 역변환이 Outcome/Facts/Feedback/RootCause를 온전히 복원함을 단언(조립·재렌더의 Log-only 재생 근거). Apply가 싣은 필드가 그대로 Verdict로 돌아온다.

package quest

import (
	"reflect"
	"testing"
)

// TestAttemptVerdict: Attempt.Verdict() reconstructs the Outcome/Facts/Feedback/RootCause
// stamped by Apply, so a failure tail can be re-rendered from the Log alone.
func TestAttemptVerdict(t *testing.T) {
	facts := []Fact{{Rule: "fmt", Where: "body", Expected: "good", Actual: "bad"}}
	a := Attempt{Try: 1, Outcome: "FAIL", Reason: "fmt: body (expected good, got bad)",
		RootCause: "fmt", Facts: facts, Feedback: "do X"}

	got := a.Verdict()
	want := Verdict{Outcome: OutFail, Facts: facts, Feedback: "do X", RootCause: "fmt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Verdict() = %+v, want %+v", got, want)
	}
}
