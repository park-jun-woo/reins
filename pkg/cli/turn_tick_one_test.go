//ff:func feature=cli type=command control=sequence level=error
//ff:what TestRunTurnTick — 단일 틱 오분기(판정 성공→렌더·카운터 리셋, 생성 에러→handleTickError, 재정렬 문서→불변식 에러, 판정 불발→차단기, 시도 소진→무제출 nil)를 고정한다.

package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestRunTurnTick pins one auto tick: a judged turn renders and resets the counter, a
// generation error routes to handleTickError without consuming a try, a reordered
// document trips the record invariant, a judgment miss counts on the breaker, and an
// exhausted item produces neither submission nor verdict (nil).
func TestRunTurnTick(t *testing.T) {
	good := llm.CallFunc(func(system, user string) (string, error) { return "good", nil })
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, good)
	consec, out := 1, &bytes.Buffer{}
	if err := rt.runTurnTick(it, &consec, out); err != nil || consec != 0 {
		t.Fatalf("judged tick = %v consec=%d, want nil/0", err, consec)
	}
	if it.State != quest.PASS || !strings.Contains(out.String(), "PASS") {
		t.Fatalf("item=%s out=%q, want PASS rendered", it.State, out.String())
	}

	bad := llm.CallFunc(func(system, user string) (string, error) { return "", errors.New("down") })
	it2 := &quest.Item{Key: "k", State: quest.TODO}
	rtGen, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it2}, bad)
	consec2 := 0
	if err := rtGen.runTurnTick(it2, &consec2, &bytes.Buffer{}); err != nil || it2.Tries != 0 || consec2 != 1 {
		t.Fatalf("generation error = %v tries=%d consec=%d, want nil/0/1", err, it2.Tries, consec2)
	}

	orig := "  - `게이트 통과` 는 `게이트`.`제출 통과` 쓰는 일반 규칙이다\n  - `판정 완료` 는 `래칫`.`hasVerdict` 쓰는 일반 규칙이다\n"
	swapped := "  - `판정 완료` 는 `래칫`.`hasVerdict` 쓰는 일반 규칙이다\n  - `게이트 통과` 는 `게이트`.`제출 통과` 쓰는 일반 규칙이다\n"
	reordered := bytes.Replace(turnMD, []byte(orig), []byte(swapped), 1)
	it3 := &quest.Item{Key: "k", State: quest.TODO}
	s3 := &quest.Session{Version: 1, Items: []*quest.Item{it3}}
	rtRe, err := newTurnRuntimeSrc(reordered, stubDef{}, nil, s3, "s", "o", good)
	if err != nil {
		t.Fatalf("newTurnRuntimeSrc(reordered): %v", err)
	}
	consec3 := 0
	if terr := rtRe.runTurnTick(it3, &consec3, &bytes.Buffer{}); terr == nil || !strings.Contains(terr.Error(), "invariant") {
		t.Fatalf("reordered tick = %v, want the record-invariant violation", terr)
	}

	it4 := &quest.Item{Key: "k", State: quest.TODO}
	rtMiss, _, _ := newTurnRT(t, fakeDef{prepErr: errors.New("prepare boom")}, &LoopOptions{MaxGenFails: 1}, []*quest.Item{it4}, good)
	consec4 := 0
	if err := rtMiss.runTurnTick(it4, &consec4, &bytes.Buffer{}); err == nil {
		t.Fatal("judgment miss at limit = nil error, want the breaker abort")
	}

	spent := &quest.Item{Key: "k", State: quest.TODO, Tries: quest.MaxTries}
	rtSpent, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{spent}, good)
	consec5 := 0
	if err := rtSpent.runTurnTick(spent, &consec5, &bytes.Buffer{}); err != nil || spent.State != quest.DONE {
		t.Fatalf("exhausted tick = %v item=%s, want nil with the defensive DONE lock", err, spent.State)
	}
}
