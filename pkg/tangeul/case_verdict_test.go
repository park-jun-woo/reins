//ff:func feature=tangeul type=helper control=sequence
//ff:what TestCaseVerdict — 케이스 판정 환원 고정: 잔존 Fail+Review는 FAIL로 집계돼 RootCause(bind.ID)와 공략집 Feedback이 찍히고 Facts 2건, 잔존 없음은 bare PASS(RootCause·Feedback 없음).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestCaseVerdict: a remaining Fail plus a remaining Review aggregate to FAIL
// with the root cause's bind.ID, two Facts, and a walkthrough Feedback; empty
// results reduce to a bare PASS with no root cause and no feedback.
func TestCaseVerdict(t *testing.T) {
	d := &Doc{}
	rt := &caseRT{
		binds: []NodeBind{
			{Name: "실패", ID: "fail-rule", Role: ast.CounterRule, Short: "sF"},
			{Name: "검토", ID: "review-rule", Role: ast.ExceptRule, Short: "sR"},
		},
		reach: map[string]int{},
	}
	v := d.caseVerdict(rt, []toulmin.EvalResult{{Trace: []toulmin.TraceEntry{
		{Name: "sF", Activated: true, Level: toulmin.Fail, Evidence: toulmin.Fact{Where: "w", Expected: "e", Actual: "a"}},
		{Name: "sR", Activated: true, Level: toulmin.Review},
	}}})
	if v.Outcome != quest.OutFail || v.RootCause != "fail-rule" {
		t.Fatalf("verdict = %+v, want FAIL rooted at fail-rule", v)
	}
	if len(v.Facts) != 2 || v.Facts[0].Rule != "fail-rule" || v.Facts[1].Rule != "review-rule" {
		t.Fatalf("facts = %+v, want [fail-rule review-rule] in document order", v.Facts)
	}
	if v.Feedback == "" {
		t.Fatal("non-PASS verdict must carry a walkthrough Feedback")
	}

	v = d.caseVerdict(rt, nil)
	if v.Outcome != quest.OutPass || v.RootCause != "" || v.Feedback != "" || v.Facts != nil {
		t.Fatalf("clean verdict = %+v, want bare PASS", v)
	}
}
