//ff:func feature=cli type=command control=sequence level=error
//ff:what TestRunTurnSubmit — 제출 엔드포인트(미존재 키 에러, 비TODO 거부, 기록 영속화 실패→Run 에러, 판정 불발→승격, 정상 FAIL 렌더·래칫)를 고정한다.

package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestRunTurnSubmit pins the `제출` endpoint: an unknown key errors from Find, a
// non-TODO item is rejected, a record-persistence failure surfaces as a Run error, a
// judgment miss promotes the gate evidence, and a judged FAIL renders and ratchets.
func TestRunTurnSubmit(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	if err := runTurnSubmit(rt, "nope", []byte("x"), &bytes.Buffer{}); err == nil {
		t.Fatal("unknown key = nil error, want the Find error")
	}

	locked := &quest.Item{Key: "k", State: quest.PASS}
	rtLocked, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{locked}, nil)
	err := runTurnSubmit(rtLocked, "k", []byte("x"), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "not TODO") {
		t.Fatalf("locked item = %v, want the not-TODO rejection", err)
	}

	it2 := &quest.Item{Key: "k", State: quest.TODO}
	rtBad, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it2}, nil)
	rtBad.outPath = rtBad.sessionPath + "/out.jsonl"
	if err := runTurnSubmit(rtBad, "k", []byte("good"), &bytes.Buffer{}); err == nil {
		t.Fatal("record persistence failure = nil error, want the Run error")
	}

	prepErr := errors.New("prepare boom")
	it3 := &quest.Item{Key: "k", State: quest.TODO}
	rtMiss, _, _ := newTurnRT(t, fakeDef{prepErr: prepErr}, nil, []*quest.Item{it3}, nil)
	if err := runTurnSubmit(rtMiss, "k", []byte("x"), &bytes.Buffer{}); !errors.Is(err, prepErr) {
		t.Fatalf("judgment miss = %v, want the promoted prepare error", err)
	}

	it4 := &quest.Item{Key: "k", State: quest.TODO}
	rtFail, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it4}, nil)
	var out bytes.Buffer
	if err := runTurnSubmit(rtFail, "k", []byte("bad"), &out); err != nil {
		t.Fatalf("judged FAIL = %v, want nil with the verdict rendered", err)
	}
	if it4.Tries != 1 || !strings.Contains(out.String(), "FAIL") {
		t.Fatalf("tries=%d out=%q, want the FAIL ratcheted and rendered", it4.Tries, out.String())
	}
}
