//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestGateVerdict — 게이트 판정 오분기(아이템 부재→에러, Prepare 에러→전파, short verdict 우선, Evaluator 경로, Rules 집계 폴백, gate.md 배선 시 문서 판정 경로)를 고정한다.

package cli

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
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

	const gateSrc = "# 게이트\n" +
		"## tangl:주제\n- 이 문서는 `g게이트` 이다\n" +
		"## tangl:참조\n- `검사` 는 `x/y` 에서 참조한다\n" +
		"## tangl:사안\n" +
		"- `제출 통과` 의 경우에\n" +
		"  - `후보 유효` 는 일반 규칙이다\n" +
		"  - `형식 오류` 는 실패를 보고하는 `검사`.`bad` 쓰는 반박 규칙이다\n" +
		"  - `형식 오류` 면 `후보 유효` 무효다\n"
	reg := tangeul.NewRegistry()
	rule := gate.Rule{
		Meta: gate.RuleMeta{ID: "형식오류", Level: gate.LevelFail},
		Check: func(ctx gate.Context) (bool, quest.Fact) {
			if s, _ := ctx.Submission.(string); s != "bad" {
				return false, quest.Fact{}
			}
			return true, quest.Fact{Where: "body", Expected: "clean", Actual: "bad"}
		},
	}
	if err := reg.RegisterPred("검사", "bad", tangeul.RulePred(rule)); err != nil {
		t.Fatalf("register: %v", err)
	}
	rtDoc, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	if err := rtDoc.wireGate(&GateOptions{Src: []byte(gateSrc), Path: "g.md", Registry: reg}); err != nil {
		t.Fatalf("wireGate: %v", err)
	}
	dctx := newTurnCtx(it, "t", false)
	dctx.Set(ctxSubmission, "bad")
	v, err = rtDoc.gateVerdict(dctx)
	if err != nil || v.Outcome != quest.OutFail || v.RootCause != "형식오류" {
		t.Fatalf("gateVerdict(gate.md, bad) = %+v/%v, want FAIL 형식오류/nil", v, err)
	}
}
