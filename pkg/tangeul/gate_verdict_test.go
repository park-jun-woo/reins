//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestGateVerdictReduction — 합성 게이트로 판정 환원을 고정한다. 워런트 2개(`유효1`·`유효2`)를 한 카운터가 함께 공격해 다중 워런트 trace 중복을 만들고, `큰문제`(Fail)가 `작은문제`(Review)를 배제한다. 입력별로 collectRemaining의 노드 dedup(카운터 Facts 정확히 1건), 배제(작은문제 탈락), Level 집계(Fail→FAIL / Review→REVIEW / 없음→PASS), RootCause(bind.ID) 환원을 검증한다. 네트워크 의존 없음 — provider 미호출.

package tangeul

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestGateVerdictReduction fixes the verdict reduction with a synthetic gate: two
// warrants (`유효1`, `유효2`) are attacked by shared counters (so a counter appears in
// both warrant traces), and `큰문제` (Fail) supersedes `작은문제` (Review). Per input it
// checks collectRemaining's node dedup (exactly one counter Fact), exclusion (작은문제
// dropped), level aggregation (Fail→FAIL / Review→REVIEW / none→PASS), and the
// RootCause (bind.ID) reduction. No ground deps — the provider is never called.
func TestGateVerdictReduction(t *testing.T) {
	const src = `# 판정테스트
## tangl:주제
- 이 문서는 ` + "`t게이트`" + ` 이다
## tangl:참조
- ` + "`검사`" + ` 는 ` + "`x/y`" + ` 에서 참조한다
## tangl:사안
- ` + "`통과`" + ` 의 경우에
  - ` + "`유효1`" + ` 는 일반 규칙이다
  - ` + "`유효2`" + ` 는 일반 규칙이다
  - ` + "`큰문제`" + ` 는 실패를 보고하는 ` + "`검사`" + `.` + "`big`" + ` 쓰는 반박 규칙이다
  - ` + "`작은문제`" + ` 는 검토를 보고하는 ` + "`검사`" + `.` + "`small`" + ` 쓰는 반박 규칙이다
  - ` + "`큰문제`" + ` 면 ` + "`유효1`" + ` 무효다
  - ` + "`큰문제`" + ` 면 ` + "`유효2`" + ` 무효다
  - ` + "`작은문제`" + ` 면 ` + "`유효1`" + ` 무효다
  - ` + "`작은문제`" + ` 면 ` + "`유효2`" + ` 무효다
  - ` + "`큰문제`" + ` 면 ` + "`작은문제`" + ` 배제한다
`
	mkRule := func(id string, key string, lvl gate.Level) gate.Rule {
		return gate.Rule{
			Meta: gate.RuleMeta{ID: id, Level: lvl},
			Check: func(ctx gate.Context) (bool, quest.Fact) {
				flags, _ := ctx.Submission.(map[string]bool)
				if !flags[key] {
					return false, quest.Fact{}
				}
				return true, quest.Fact{Where: id, Expected: "clean", Actual: key}
			},
		}
	}
	reg := NewRegistry()
	if err := reg.RegisterPred("검사", "big", RulePred(mkRule("big", "big", gate.LevelFail))); err != nil {
		t.Fatal(err)
	}
	if err := reg.RegisterPred("검사", "small", RulePred(mkRule("small", "small", gate.LevelReview))); err != nil {
		t.Fatal(err)
	}
	d, err := Load([]byte(src), "synthetic.md", reg)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	provider := func(name string, gctx gate.Context, snap *ground.Snapshot) (string, error) {
		t.Fatalf("provider must not be called (no ground deps), got %q", name)
		return "", nil
	}

	cases := []struct {
		name      string
		flags     map[string]bool
		outcome   quest.Outcome
		rootCause string
		facts     []quest.Fact
	}{
		{"big only (dedup across 2 warrants)", map[string]bool{"big": true}, quest.OutFail, "big",
			[]quest.Fact{{Rule: "big", Where: "big", Expected: "clean", Actual: "big"}}},
		{"small only", map[string]bool{"small": true}, quest.OutReview, "small",
			[]quest.Fact{{Rule: "small", Where: "small", Expected: "clean", Actual: "small"}}},
		{"big supersedes small", map[string]bool{"big": true, "small": true}, quest.OutFail, "big",
			[]quest.Fact{{Rule: "big", Where: "big", Expected: "clean", Actual: "big"}}},
		{"clean", map[string]bool{}, quest.OutPass, "", nil},
	}

	for _, tc := range cases {
		flags := tc.flags
		gctx := gate.Context{Item: &quest.Item{Key: "K"}, Submission: flags}
		v, err := d.GateVerdict("통과", gctx, ground.NewSnapshot(nil), provider)
		if err != nil {
			t.Fatalf("%s: GateVerdict error: %v", tc.name, err)
		}
		if v.Outcome != tc.outcome {
			t.Fatalf("%s: Outcome = %s, want %s", tc.name, v.Outcome, tc.outcome)
		}
		if v.RootCause != tc.rootCause {
			t.Fatalf("%s: RootCause = %q, want %q", tc.name, v.RootCause, tc.rootCause)
		}
		if !reflect.DeepEqual(v.Facts, tc.facts) {
			t.Fatalf("%s: Facts = %+v, want %+v", tc.name, v.Facts, tc.facts)
		}
	}
}
