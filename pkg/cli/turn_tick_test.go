//ff:func feature=cli type=command control=sequence level=error
//ff:what TestRunTurnLoop — 틱 루프(빈 세션 즉시 종료, --max-items 상한 중단, questComplete 에러 전파)를 고정한다.

package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestRunTurnLoop pins the tick runner: an all-terminal session ends immediately with
// zero processed, maxItems stops after the cap leaving the rest TODO, and a document
// whose 퀘스트 완료 case is missing propagates the questComplete error.
func TestRunTurnLoop(t *testing.T) {
	rtEmpty, _, _ := newTurnRT(t, stubDef{}, nil, nil, nil)
	var outEmpty bytes.Buffer
	if err := runTurnLoop(rtEmpty, 0, &outEmpty); err != nil || !strings.Contains(outEmpty.String(), "processed 0 item(s)") {
		t.Fatalf("empty = %v %q, want immediate stop with 0 processed", err, outEmpty.String())
	}

	backend := llm.CallFunc(func(system, user string) (string, error) { return "good", nil })
	a := &quest.Item{Key: "a", State: quest.TODO}
	b := &quest.Item{Key: "b", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{a, b}, backend)
	var out bytes.Buffer
	if err := runTurnLoop(rt, 1, &out); err != nil {
		t.Fatalf("maxItems=1 = %v, want nil", err)
	}
	if a.State != quest.PASS || b.State != quest.TODO || !strings.Contains(out.String(), "processed 1 item(s)") {
		t.Fatalf("a=%s b=%s out=%q, want the cap to stop after one item", a.State, b.State, out.String())
	}

	renamed := bytes.ReplaceAll(turnMD, []byte("`퀘스트 완료`"), []byte("`퀘스트 종결`"))
	it := &quest.Item{Key: "k", State: quest.TODO}
	s := &quest.Session{Version: 1, Items: []*quest.Item{it}}
	rtBad, err := newTurnRuntimeSrc(renamed, stubDef{}, nil, s, "s", "o", nil)
	if err != nil {
		t.Fatalf("newTurnRuntimeSrc(renamed): %v", err)
	}
	if err := runTurnLoop(rtBad, 0, &bytes.Buffer{}); err == nil {
		t.Fatal("renamed 퀘스트 완료 case = nil error, want the questComplete error")
	}
}
