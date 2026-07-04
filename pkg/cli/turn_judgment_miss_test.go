//ff:func feature=cli type=command control=sequence level=error
//ff:what TestTurnJudgmentMiss — 판정 불발 차단(차단기 확장). ① 항상 Prepare 에러를 내는 게이트로 runTurnLoop → 생성 실패와 같은 카운터로 M회 계수 후 에러 중단, 아이템 TODO 유지(제출물은 생성됨·상태 불변). ② 같은 상태에서 runTurnSubmit은 게이트 evidence의 error를 명령 에러로 승격.

package cli

import (
	"bytes"
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnJudgmentMiss pins the judgment-miss extension of the breaker: an always-erroring
// gate (Prepare error) counts on the same counter and aborts the loop after M ticks with the
// item still TODO; runTurnSubmit in the same state promotes the gate evidence error.
func TestTurnJudgmentMiss(t *testing.T) {
	prepErr := errors.New("prepare boom")
	backend := llm.CallFunc(func(_, _ string) (string, error) { return "payload", nil })

	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, fakeDef{prepErr: prepErr}, &LoopOptions{}, []*quest.Item{it}, backend)
	var out bytes.Buffer
	err := runTurnLoop(rt, 0, &out)
	if err == nil {
		t.Fatal("runTurnLoop = nil, want breaker abort on persistent judgment miss")
	}
	if it.State != quest.TODO || it.Tries != 0 {
		t.Fatalf("item = %s tries=%d, want TODO/0", it.State, it.Tries)
	}

	it2 := &quest.Item{Key: "k", State: quest.TODO}
	rt2, _, _ := newTurnRT(t, fakeDef{prepErr: prepErr}, nil, []*quest.Item{it2}, nil)
	serr := runTurnSubmit(rt2, "k", []byte("payload"), &bytes.Buffer{})
	if !errors.Is(serr, prepErr) {
		t.Fatalf("runTurnSubmit err = %v, want the promoted prepare error", serr)
	}
}
