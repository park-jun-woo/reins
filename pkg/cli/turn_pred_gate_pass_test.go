//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestPredGatePass — 제출 통과 술어(기존 CtxVerdict 재사용, Prepare 에러→CtxGateErr 적재·불발, 정상→판정 계산·CtxVerdict 메모)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/pkg/toulmin"

	"errors"
)

// TestPredGatePass pins the gate predicate: a preexisting CtxVerdict is read without
// re-evaluation, a Prepare error is stored under CtxGateErr and returned as evidence,
// and a computed verdict is memoized under CtxVerdict.
func TestPredGatePass(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	memo := toulmin.NewContext()
	memo.Set(tangeul.CtxVerdict, quest.Verdict{Outcome: quest.OutPass})
	if on, _ := rt.predGatePass().Fn(memo, nil); !on {
		t.Fatal("gatePass(memoized PASS) = false, want true")
	}

	prepErr := errors.New("prepare boom")
	rtErr, _, _ := newTurnRT(t, fakeDef{prepErr: prepErr}, nil, []*quest.Item{it}, nil)
	errCtx := newTurnCtx(it, "t", false)
	on, ev := rtErr.predGatePass().Fn(errCtx, nil)
	if on || ev != prepErr {
		t.Fatalf("gatePass(prepare error) = %v/%v, want false/the error", on, ev)
	}
	if v, ok := errCtx.Get(ctxGateErr); !ok || v != prepErr {
		t.Fatalf("CtxGateErr = %v/%v, want the stored prepare error", v, ok)
	}

	ctx := newTurnCtx(it, "t", false)
	ctx.Set(ctxSubmission, "good")
	if on, _ := rt.predGatePass().Fn(ctx, nil); !on {
		t.Fatal("gatePass(good submission) = false, want true")
	}
	if _, ok := ctx.Get(tangeul.CtxVerdict); !ok {
		t.Fatal("computed verdict was not memoized under CtxVerdict")
	}
}
