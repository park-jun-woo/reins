//ff:func feature=cli type=helper control=sequence
//ff:what TestLastJudged — Log 뒤에서부터 trailing 생성 에러를 건너뛴 마지막 판정 Attempt 선택을 고정. (a) 빈 Log→nil (b) 마지막이 판정→그 Attempt (c) trailing 생성 에러 1~2건 스킵→직전 FAIL (d) 생성 에러뿐→nil.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestLastJudged pins composeFromLog's assembly anchor: lastJudged scans from the back,
// skips trailing generation errors (Kind==KindGenerateError), and returns the last
// judged Attempt (Kind=="") or nil when none exists.
func TestLastJudged(t *testing.T) {
	fail := quest.Attempt{Outcome: "FAIL", RootCause: "fmt"}
	pass := quest.Attempt{Outcome: "PASS"}
	genErr := quest.Attempt{Kind: quest.KindGenerateError, Outcome: "FAIL", RootCause: "backend-error"}

	t.Run("a: empty log yields nil", func(t *testing.T) {
		if got := lastJudged(&quest.Item{Key: "a"}); got != nil {
			t.Fatalf("lastJudged(empty) = %+v, want nil", got)
		}
	})

	t.Run("b: last entry judged — returned as-is", func(t *testing.T) {
		it := &quest.Item{Key: "a", Log: []quest.Attempt{fail, pass}}
		got := lastJudged(it)
		if got == nil || got.Outcome != "PASS" {
			t.Fatalf("lastJudged = %+v, want the trailing PASS attempt", got)
		}
		if got != &it.Log[1] {
			t.Fatalf("lastJudged returned a copy, want pointer into it.Log")
		}
	})

	t.Run("c: trailing generate-errors skipped — prior FAIL wins", func(t *testing.T) {
		it := &quest.Item{Key: "a", Log: []quest.Attempt{fail, genErr, genErr}}
		got := lastJudged(it)
		if got == nil || got.Outcome != "FAIL" || got.Kind != "" {
			t.Fatalf("lastJudged = %+v, want the judged FAIL before the generate-errors", got)
		}
	})

	t.Run("d: only generate-errors yields nil", func(t *testing.T) {
		it := &quest.Item{Key: "a", Log: []quest.Attempt{genErr}}
		if got := lastJudged(it); got != nil {
			t.Fatalf("lastJudged(gen-errors only) = %+v, want nil", got)
		}
	})
}
