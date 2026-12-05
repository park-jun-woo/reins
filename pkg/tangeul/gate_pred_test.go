//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestGatePred — 게이트 문서 술어 래핑 전 분기 고정: ID는 Subject.케이스, CtxGate 미주입·비-gate.Context는 (false,nil) 비발동, 정상 평가는 (PASS==true, Verdict)와 CtxVerdict 메모이즈(2회째는 메모 분기), 미지 entry 케이스는 (false, err).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestGatePred: the pred ID is Subject.entryCase; a missing CtxGate and a
// non-gate.Context no-fire as (false, nil); a real evaluation returns
// (Outcome==PASS, Verdict) and memoizes it under CtxVerdict (the second call
// takes the memo branch); an unknown entry case surfaces (false, error).
func TestGatePred(t *testing.T) {
	src := `# 하위
## tangl:주제
- 이 문서는 ` + "`하위게이트`" + ` 이다
## tangl:사안
- ` + "`케이스`" + ` 의 경우에
  - ` + "`유효`" + ` 는 일반 규칙이다
`
	d, err := Load([]byte(src), "sub.md", NewRegistry())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	newSnap := func() *ground.Snapshot { return ground.NewSnapshot(nil) }
	p := GatePred(d, "케이스", newSnap, nil)
	if p.ID != "하위게이트.케이스" {
		t.Fatalf("ID = %q, want 하위게이트.케이스", p.ID)
	}
	if ok, ev := p.Fn(toulmin.NewContext(), nil); ok != -1.0 || ev != nil {
		t.Fatalf("missing CtxGate: (%v, %v), want (false, nil)", ok, ev)
	}
	bad := toulmin.NewContext()
	bad.Set(CtxGate, 42)
	if ok, ev := p.Fn(bad, nil); ok != -1.0 || ev != nil {
		t.Fatalf("non-gate.Context: (%v, %v), want (false, nil)", ok, ev)
	}

	ctx := toulmin.NewContext()
	ctx.Set(CtxGate, gate.Context{Item: &quest.Item{Key: "K"}})
	ok, ev := p.Fn(ctx, nil)
	v, isV := ev.(quest.Verdict)
	if ok != 1.0 || !isV || v.Outcome != quest.OutPass {
		t.Fatalf("evaluate: (%v, %+v), want (true, PASS verdict)", ok, ev)
	}
	if memo, has := ctx.Get(CtxVerdict); !has || memo.(quest.Verdict).Outcome != quest.OutPass {
		t.Fatalf("memo = (%v, %v), want the verdict stored under CtxVerdict", memo, has)
	}
	if ok2, ev2 := p.Fn(ctx, nil); ok2 != 1.0 || ev2.(quest.Verdict).Outcome != quest.OutPass {
		t.Fatalf("memo hit: (%v, %+v), want the same PASS without re-evaluating", ok2, ev2)
	}

	pErr := GatePred(d, "없는케이스", newSnap, nil)
	ectx := toulmin.NewContext()
	ectx.Set(CtxGate, gate.Context{})
	ok, ev = pErr.Fn(ectx, nil)
	if err, isErr := ev.(error); ok != -1.0 || !isErr || err == nil {
		t.Fatalf("unknown entry case: (%v, %+v), want (false, error)", ok, ev)
	}
}
