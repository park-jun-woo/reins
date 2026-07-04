//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestWireGateBranches — wireGate의 잔여 분기를 고정한다(happy path는 TestWireGate). nil g는 무동작(legacy 판정 유지), Src 없이 Path만 있으면 os.ReadFile로 읽어 배선(명시 Case는 기본값을 덮음), 읽기 실패는 "gate: read" 명령 에러, Src만 있고 Path가 비면 표시명이 "gate.md"로 폴백하고 깨진 문서는 tangeul.Load 에러로 즉시 반환된다.

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// TestWireGateBranches pins wireGate's remaining branches (TestWireGate owns the happy
// path): a nil g is a no-op that keeps the legacy judgment, a Path without Src is read via
// os.ReadFile and wired (an explicit Case overrides the default), a failing read is a
// "gate: read" command error, and an Src with an empty Path falls back to the "gate.md"
// display name — where a broken document returns the tangeul.Load error immediately.
func TestWireGateBranches(t *testing.T) {
	const src = "# 게이트\n" +
		"## tangl:주제\n- 이 문서는 `g게이트` 이다\n" +
		"## tangl:참조\n- `검사` 는 `x/y` 에서 참조한다\n" +
		"## tangl:사안\n" +
		"- `제출 통과` 의 경우에\n" +
		"  - `후보 유효` 는 일반 규칙이다\n" +
		"  - `형식 오류` 는 실패를 보고하는 `검사`.`bad` 쓰는 반박 규칙이다\n" +
		"  - `형식 오류` 면 `후보 유효` 무효다\n"
	newReg := func(t *testing.T) *tangeul.Registry {
		t.Helper()
		reg := tangeul.NewRegistry()
		rule := gate.Rule{
			Meta:  gate.RuleMeta{ID: "형식오류", Level: gate.LevelFail},
			Check: func(gate.Context) (bool, quest.Fact) { return false, quest.Fact{} },
		}
		if err := reg.RegisterPred("검사", "bad", tangeul.RulePred(rule)); err != nil {
			t.Fatalf("register: %v", err)
		}
		return reg
	}
	newRT := func(t *testing.T) *turnRuntime {
		t.Helper()
		rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{{Key: "K", State: quest.TODO}}, nil)
		return rt
	}

	t.Run("nil gate is a no-op", func(t *testing.T) {
		rt := newRT(t)
		if err := rt.wireGate(nil); err != nil {
			t.Fatalf("wireGate(nil) = %v, want nil", err)
		}
		if rt.gateDoc != nil || rt.gateCase != "" || rt.newSnap != nil {
			t.Fatalf("wireGate(nil) touched the gate fields: %+v", rt)
		}
	})

	t.Run("path without src reads the file and an explicit case wins", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "gate.md")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatalf("write gate.md: %v", err)
		}
		rt := newRT(t)
		if err := rt.wireGate(&GateOptions{Path: p, Case: "제출 통과", Registry: newReg(t)}); err != nil {
			t.Fatalf("wireGate: %v", err)
		}
		if rt.gateDoc == nil || rt.gateCase != "제출 통과" || rt.newSnap == nil {
			t.Fatalf("wireGate did not set the gate fields: %+v", rt)
		}
	})

	t.Run("unreadable path is a command error", func(t *testing.T) {
		rt := newRT(t)
		err := rt.wireGate(&GateOptions{Path: filepath.Join(t.TempDir(), "absent.md"), Registry: newReg(t)})
		if err == nil || !strings.Contains(err.Error(), "gate: read") {
			t.Fatalf("wireGate = %v, want a gate: read error", err)
		}
	})

	t.Run("empty path defaults the name and a broken doc fails Load", func(t *testing.T) {
		rt := newRT(t)
		err := rt.wireGate(&GateOptions{Src: []byte("# 깨진 문서\n"), Registry: newReg(t)})
		if err == nil || !strings.Contains(err.Error(), "gate.md") {
			t.Fatalf("wireGate = %v, want a tangeul.Load error naming gate.md", err)
		}
		if rt.gateDoc != nil {
			t.Fatalf("a failed Load must not wire gateDoc: %+v", rt.gateDoc)
		}
	})
}
