//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestGatePredFail — 게이트 문서 술어의 비통과 분기 고정: 평가 결과가 FAIL이면 (-1, Verdict), CtxVerdict 메모가 FAIL이면 재평가 없이 (-1, 메모 Verdict).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestGatePredFail: a gate evaluation that ends FAIL yields (-1, Verdict), and a
// memoized FAIL verdict under CtxVerdict yields (-1, that verdict) without
// re-evaluating.
func TestGatePredFail(t *testing.T) {
	src := `# 하위
## tangl:주제
- 이 문서는 ` + "`하위게이트`" + ` 이다
## tangl:참조
- ` + "`검사`" + ` 는 ` + "`x/y`" + ` 에서 참조한다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 일반 규칙이다
  - ` + "`문제`" + ` 는 실패를 보고하는 ` + "`검사`" + `.` + "`bad`" + ` 쓰는 반박 규칙이다
  - ` + "`문제`" + ` 면 ` + "`유효`" + ` 무효다
`
	bad := gate.Rule{
		Meta: gate.RuleMeta{ID: "bad", Level: gate.LevelFail},
		Check: func(gate.Context) (bool, quest.Fact) {
			return true, quest.Fact{Where: "bad", Expected: "clean", Actual: "bad"}
		},
	}
	reg := NewRegistry()
	if err := reg.RegisterPred("검사", "bad", RulePred(bad)); err != nil {
		t.Fatal(err)
	}
	d, err := Load([]byte(src), "sub.md", reg)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	p := GatePred(d, "케이스", func() *ground.Snapshot { return ground.NewSnapshot(nil) }, nil)

	ctx := toulmin.NewContext()
	ctx.Set(CtxGate, gate.Context{Item: &quest.Item{Key: "K"}})
	v, ev := p.Fn(ctx, nil)
	if verdict, isV := ev.(quest.Verdict); v != -1.0 || !isV || verdict.Outcome != quest.OutFail {
		t.Fatalf("evaluate: (%v, %+v), want (-1, FAIL verdict)", v, ev)
	}

	memo := toulmin.NewContext()
	memo.Set(CtxVerdict, quest.Verdict{Outcome: quest.OutReview})
	v, ev = p.Fn(memo, nil)
	if verdict, isV := ev.(quest.Verdict); v != -1.0 || !isV || verdict.Outcome != quest.OutReview {
		t.Fatalf("memo hit: (%v, %+v), want (-1, the memoized REVIEW verdict)", v, ev)
	}
}
