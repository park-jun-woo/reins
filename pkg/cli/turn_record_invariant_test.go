//ff:func feature=cli type=command control=sequence level=error
//ff:what TestTurnRecordInvariant — 기록 불변식 이중 보장(결정 1). `게이트 통과`/`판정 완료` 두 노드 선언 순서를 교환한 재정렬 변형 turn.md에서 runTurnSubmit이 불변식 위반 에러를 낸다("CtxVerdict 존재하나 recordAttempt 미발화"). 판정 완료가 먼저 평가돼 CtxVerdict가 아직 비어 recordAttempt가 침묵 누락되는 재정렬 사고를 실행기가 구조적으로 잡음을 고정한다.

package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnRecordInvariant pins decision 1's double guarantee: on a reordered turn.md that
// swaps the `게이트 통과` and `판정 완료` node declarations, runTurnSubmit returns an
// invariant-violation error — the runner structurally catches the silent record omission a
// reorder would cause.
func TestTurnRecordInvariant(t *testing.T) {
	orig := "  - `게이트 통과` 는 `게이트`.`제출 통과` 쓰는 일반 규칙이다\n  - `판정 완료` 는 `래칫`.`hasVerdict` 쓰는 일반 규칙이다\n"
	swapped := "  - `판정 완료` 는 `래칫`.`hasVerdict` 쓰는 일반 규칙이다\n  - `게이트 통과` 는 `게이트`.`제출 통과` 쓰는 일반 규칙이다\n"
	reordered := bytes.Replace(turnMD, []byte(orig), []byte(swapped), 1)
	if bytes.Equal(reordered, turnMD) {
		t.Fatal("reorder replacement did not match — check turn.md declaration text")
	}

	dir := t.TempDir()
	sp := filepath.Join(dir, "session.json")
	op := filepath.Join(dir, "out.jsonl")
	it := &quest.Item{Key: "k", State: quest.TODO}
	s := &quest.Session{Version: 1, Items: []*quest.Item{it}}
	if err := s.Save(sp); err != nil {
		t.Fatalf("save: %v", err)
	}
	rt, err := newTurnRuntimeSrc(reordered, fakeDef{short: &quest.Verdict{Outcome: quest.OutFail}}, nil, s, sp, op, nil)
	if err != nil {
		t.Fatalf("newTurnRuntimeSrc (reordered): %v", err)
	}
	serr := runTurnSubmit(rt, "k", []byte("x"), &bytes.Buffer{})
	if serr == nil || !strings.Contains(serr.Error(), "invariant") {
		t.Fatalf("runTurnSubmit err = %v, want a record-invariant violation", serr)
	}
}
