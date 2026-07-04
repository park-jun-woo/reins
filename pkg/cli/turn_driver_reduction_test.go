//ff:func feature=cli type=command control=sequence level=error
//ff:what TestTurnDriverReduction — 드라이버 규칙 환원 골든. CtxAuto만 다른 두 실행이 같은 turn 문서를 구동함을 고정한다: 수동(runTurnNext)은 `생성`.`complete` 미발화(백엔드 0회)·프롬프트만, 자동(runTurnLoop)은 생성→판정→기록까지 진행해 아이템을 PASS로 잠근다. 차이는 코드 분기가 아니라 규칙 `자동 구동` 하나다.

package cli

import (
	"bytes"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnDriverReduction pins the driver-rule reduction golden: two runs differing only by
// CtxAuto drive the same turn document. Manual (runTurnNext) never fires 생성.complete (zero
// backend calls) and only prints the prompt; automatic (runTurnLoop) proceeds through
// generate→judge→record and locks the item PASS. The difference is one rule, not a branch.
func TestTurnDriverReduction(t *testing.T) {
	manualCalls, autoCalls := 0, 0
	manualBackend := llm.CallFunc(func(_, _ string) (string, error) { manualCalls++; return "good", nil })
	autoBackend := llm.CallFunc(func(_, _ string) (string, error) { autoCalls++; return "good", nil })

	rtM, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{{Key: "k", State: quest.TODO}}, manualBackend)
	var mout bytes.Buffer
	if err := runTurnNext(rtM, &mout); err != nil {
		t.Fatalf("runTurnNext: %v", err)
	}
	if manualCalls != 0 {
		t.Fatalf("manual backend calls = %d, want 0 (자동 구동 inactive)", manualCalls)
	}

	itA := &quest.Item{Key: "k", State: quest.TODO}
	rtA, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{itA}, autoBackend)
	var aout bytes.Buffer
	if err := runTurnLoop(rtA, 0, &aout); err != nil {
		t.Fatalf("runTurnLoop: %v", err)
	}
	if autoCalls < 1 {
		t.Fatalf("auto backend calls = %d, want >= 1 (자동 구동 active)", autoCalls)
	}
	if itA.State != quest.PASS {
		t.Fatalf("auto item state = %s, want PASS", itA.State)
	}
}
