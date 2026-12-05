//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestGateVerdict — 게이트 판정 오분기(아이템 부재→에러, Prepare 에러→전파, short verdict 우선, Evaluator 경로, Rules 집계 폴백)를 고정한다.

package cli

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestGateVerdict pins the verdict computation: a ctx without an item errors, a
// Prepare error propagates, a short verdict wins, a gate.Evaluator def judges via its
// graph, and a plain def falls back to gate.Evaluate over Rules().
func TestGateVerdict(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	if _, err := rt.gateVerdict(toulmin.NewContext()); err == nil {
		t.Fatal("gateVerdict(no item) = nil error, want the no-item error")
	}

	prepErr := errors.New("prepare boom")
	rtErr, _, _ := newTurnRT(t, fakeDef{prepErr: prepErr}, nil, []*quest.Item{it}, nil)
	if _, err := rtErr.gateVerdict(newTurnCtx(it, "t", false)); !errors.Is(err, prepErr) {
		t.Fatalf("gateVerdict(prepare error) = %v, want the propagated error", err)
	}

	short := &quest.Verdict{Outcome: quest.OutSkip}
	rtShort, _, _ := newTurnRT(t, fakeDef{short: short}, nil, []*quest.Item{it}, nil)
	v, err := rtShort.gateVerdict(newTurnCtx(it, "t", false))
	if err != nil || v.Outcome != quest.OutSkip {
		t.Fatalf("gateVerdict(short) = %v/%v, want SKIPPED/nil", v, err)
	}

	rtGraph, _, _ := newTurnRT(t, graphDef{}, nil, []*quest.Item{it}, nil)
	gctx := newTurnCtx(it, "t", false)
	gctx.Set(ctxSubmission, "bad")
	v, err = rtGraph.gateVerdict(gctx)
	if err != nil || v.Outcome != quest.OutFail {
		t.Fatalf("gateVerdict(Evaluator, bad) = %v/%v, want FAIL/nil", v, err)
	}

	rctx := newTurnCtx(it, "t", false)
	rctx.Set(ctxSubmission, "good")
	v, err = rt.gateVerdict(rctx)
	if err != nil || v.Outcome != quest.OutPass {
		t.Fatalf("gateVerdict(Rules, good) = %v/%v, want PASS/nil", v, err)
	}
}
