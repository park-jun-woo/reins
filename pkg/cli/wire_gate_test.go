//ff:func feature=cli type=command control=sequence level=error
//ff:what TestWireGate — Options.Gate 배선 시 판정이 gate.md 문서로 넘어가는지 고정한다. wireGate가 gate.md를 로드해 rt.gateDoc/gateCase/newSnap을 채우면, 같은 심볼 `게이트`.`제출 통과`가 legacy Rules가 아니라 gateDoc.GateVerdict를 타 "bad" 제출은 FAIL(형식오류)·"good" 제출은 PASS로 잠근다(stubDef.Prepare가 raw를 Submission 문자열로 넘김). Provider·Resolver nil(ground 미사용)·Case 기본값("제출 통과") 경로를 함께 커버한다.

package cli

import (
	"bytes"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// TestWireGate pins that Options.Gate routes judgment to the gate.md document: wireGate
// loads gate.md and fills rt.gateDoc/gateCase/newSnap, so the same `게이트`.`제출 통과`
// symbol takes gateDoc.GateVerdict (not the legacy Rules) — a "bad" submission FAILs and a
// "good" one is locked PASS (stubDef.Prepare passes raw as the Submission string). It also
// covers the nil Provider/Resolver (no ground) and default Case ("제출 통과") paths.
func TestWireGate(t *testing.T) {
	const src = "# 게이트\n" +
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
			return true, quest.Fact{Where: "email", Expected: "clean", Actual: "bad"}
		},
	}
	if err := reg.RegisterPred("검사", "bad", tangeul.RulePred(rule)); err != nil {
		t.Fatalf("register: %v", err)
	}
	gateOpts := &GateOptions{Src: []byte(src), Path: "g.md", Registry: reg} // Case "" ⇒ "제출 통과"

	submit := func(t *testing.T, raw string) *quest.Item {
		t.Helper()
		it := &quest.Item{Key: "K", State: quest.TODO}
		rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
		if err := rt.wireGate(gateOpts); err != nil {
			t.Fatalf("wireGate: %v", err)
		}
		if rt.gateDoc == nil || rt.gateCase != "제출 통과" || rt.newSnap == nil {
			t.Fatalf("wireGate did not set the gate fields: %+v", rt)
		}
		if err := runTurnSubmit(rt, "K", []byte(raw), &bytes.Buffer{}); err != nil {
			t.Fatalf("runTurnSubmit(%q): %v", raw, err)
		}
		return it
	}

	if it := submit(t, "bad"); it.State != quest.TODO || len(it.Log) != 1 || it.Log[0].Outcome != string(quest.OutFail) {
		t.Fatalf("bad submission: state=%q log=%+v, want a recorded FAIL (item stays TODO)", it.State, it.Log)
	}
	if it := submit(t, "good"); it.State != quest.PASS {
		t.Fatalf("good submission: state=%q, want PASS locked by the gate.md verdict", it.State)
	}
}
