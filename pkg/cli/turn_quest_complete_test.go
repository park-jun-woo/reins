//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestQuestComplete — 종료 판정(TODO 잔존→false, 전원 종결→true, `퀘스트 완료` 사안 부재 문서→EvaluateCase 에러 전파)을 고정한다.

package cli

import (
	"bytes"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestQuestComplete pins the termination check: a remaining TODO keeps it false, an
// all-terminal session activates it, and a document whose 퀘스트 완료 case was renamed
// propagates the EvaluateCase error.
func TestQuestComplete(t *testing.T) {
	todo := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{todo}, nil)
	if done, err := rt.questComplete(); err != nil || done {
		t.Fatalf("questComplete(TODO remains) = %v/%v, want false/nil", done, err)
	}

	pass := &quest.Item{Key: "k", State: quest.PASS}
	rtDone, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{pass}, nil)
	if done, err := rtDone.questComplete(); err != nil || !done {
		t.Fatalf("questComplete(all terminal) = %v/%v, want true/nil", done, err)
	}

	renamed := bytes.ReplaceAll(turnMD, []byte("`퀘스트 완료`"), []byte("`퀘스트 종결`"))
	if bytes.Equal(renamed, turnMD) {
		t.Fatal("case rename did not match — check the turn.md case name")
	}
	s := &quest.Session{Version: 1, Items: []*quest.Item{todo}}
	rtBad, err := newTurnRuntimeSrc(renamed, stubDef{}, nil, s, "s", "o", nil)
	if err != nil {
		t.Fatalf("newTurnRuntimeSrc(renamed): %v", err)
	}
	if _, err := rtBad.questComplete(); err == nil {
		t.Fatal("questComplete(renamed case) = nil error, want the unknown-case error")
	}
}
