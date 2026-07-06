//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestGateDocVerdict — gateDocVerdict(gate.md 판정 반쪽)의 전 분기를 고정한다. errDef Prepare 에러는 verdict 없이 전파, stubDef "skip"은 Prepare short-circuit로 SKIPPED(문서 미개입), 나머지는 gateDoc.GateVerdict가 판정해 "bad"는 FAIL(형식오류 RootCause)·"good"은 PASS. computeVerdict와 대칭인 순수 계산 — Apply/Save 없음(상태 불변).

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// TestGateDocVerdict pins every branch of gateDocVerdict, the gate.md compute half: an
// errDef Prepare error propagates with no verdict, stubDef's "skip" short-circuits to
// SKIPPED via Prepare (the document never runs), and otherwise gateDoc.GateVerdict judges —
// "bad" FAILs with the 형식오류 RootCause and "good" PASSes. It is the pure computation
// symmetric to computeVerdict: no Apply/Save, so the item state is unchanged.
func TestGateDocVerdict(t *testing.T) {
	const src = "# 게이트\n" +
		"## tangl:주제\n- 이 문서는 `g게이트` 이다\n" +
		"## tangl:참조\n- `검사` 는 `x/y` 에서 참조한다\n" +
		"## tangl:사안\n" +
		"- `제출 통과` 의 경우에\n" +
		"  - `후보 유효` 는 일반 규칙이다\n" +
		"  - `형식 오류` 는 실패를 보고하는 `검사`.`bad` 쓰는 반박 규칙이다\n" +
		"  - `형식 오류` 면 `후보 유효` 무효다\n"

	newRT := func(t *testing.T, def gate.Definition) (*turnRuntime, *quest.Item) {
		t.Helper()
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
		it := &quest.Item{Key: "K", State: quest.TODO}
		rt, _, _ := newTurnRT(t, def, nil, []*quest.Item{it}, nil)
		if err := rt.wireGate(&GateOptions{Src: []byte(src), Path: "g.md", Registry: reg}); err != nil {
			t.Fatalf("wireGate: %v", err)
		}
		return rt, it
	}

	t.Run("prepare error propagates", func(t *testing.T) {
		rt, it := newRT(t, errDef{prepareErr: true})
		if _, err := rt.gateDocVerdict(it, []byte("x"), false); err == nil {
			t.Fatal("gateDocVerdict = nil error, want Prepare error")
		}
	})

	t.Run("prepare short-circuit SKIP bypasses the document", func(t *testing.T) {
		rt, it := newRT(t, stubDef{})
		v, err := rt.gateDocVerdict(it, []byte("skip"), false)
		if err != nil {
			t.Fatalf("gateDocVerdict: %v", err)
		}
		if v.Outcome != quest.OutSkip {
			t.Fatalf("outcome = %v, want SKIPPED short-circuit", v.Outcome)
		}
	})

	t.Run("document judges bad FAIL and good PASS", func(t *testing.T) {
		rt, it := newRT(t, stubDef{})
		v, err := rt.gateDocVerdict(it, []byte("bad"), false)
		if err != nil {
			t.Fatalf("gateDocVerdict(bad): %v", err)
		}
		if v.Outcome != quest.OutFail || v.RootCause != "형식오류" {
			t.Fatalf("bad verdict = %+v, want FAIL with RootCause 형식오류", v)
		}
		v, err = rt.gateDocVerdict(it, []byte("good"), false)
		if err != nil {
			t.Fatalf("gateDocVerdict(good): %v", err)
		}
		if v.Outcome != quest.OutPass {
			t.Fatalf("good verdict = %+v, want PASS", v)
		}
		if it.State != quest.TODO {
			t.Fatalf("state = %v, want TODO (gateDocVerdict does not apply)", it.State)
		}
	})
}
