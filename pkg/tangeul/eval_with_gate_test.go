//ff:func feature=tangeul type=helper control=sequence
//ff:what TestEvalWithGate — 게이트 ctx 어댑터 고정: 조립된 케이스를 Trace 켠 채 평가하고, CtxGate로 실은 gate.Context를 술어가 그대로 꺼내 읽는다(Source 마커로 증명).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestEvalWithGate: it evaluates an assembled case with Trace on, and the
// predicate reads back the exact gate.Context stored under CtxGate (proven by
// the Source marker driving the node active).
func TestEvalWithGate(t *testing.T) {
	src := `# 평가
## tangl:주제
- 이 문서는 ` + "`e게이트`" + ` 이다
## tangl:참조
- ` + "`검사`" + ` 는 ` + "`x/y`" + ` 에서 참조한다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 ` + "`검사`" + `.` + "`probe`" + ` 쓰는 일반 규칙이다
`
	reg := NewRegistry()
	probe := Pred{ID: "probe", Fn: func(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
		v, ok := ctx.Get(CtxGate)
		gctx, ok2 := v.(gate.Context)
		if ok && ok2 && gctx.Source == "마커" {
			return 1.0, nil
		}
		return -1.0, nil
	}}
	if err := reg.RegisterPred("검사", "probe", probe); err != nil {
		t.Fatal(err)
	}
	d, err := Load([]byte(src), "e.md", reg)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	results, err := evalWithGate(d.cases["케이스"], gate.Context{Source: "마커"})
	if err != nil {
		t.Fatalf("evalWithGate: %v", err)
	}
	if !CaseActive(results) {
		t.Fatalf("results = %+v, want the probe active (gctx delivered)", results)
	}
	if len(results) == 0 || len(results[0].Trace) == 0 {
		t.Fatalf("results = %+v, want trace on", results)
	}
}
