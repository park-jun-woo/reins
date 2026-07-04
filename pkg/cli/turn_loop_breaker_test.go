//ff:func feature=cli type=command control=iteration dimension=1 level=error
//ff:what TestTurnLoopBreaker — 루프 차단기 골든(결정 2). ① 항상 생성 에러인 백엔드로 runTurnLoop → 정확히 M회(기본 3) 기록 후 에러 반환, 종료 시 State==TODO·Tries==0·Log에 Kind=generate-error Attempt M개(DONE 미태움). ② MaxGenFails=1 변형은 1회에서 중단. ③ 2회 실패 후 성공하면 카운터 리셋으로 차단 없이 PASS.

package cli

import (
	"bytes"
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnLoopBreaker pins the circuit breaker (decision 2): an always-erroring backend
// aborts after exactly M records (item TODO, Tries 0, M generate-error Attempts, not DONE);
// MaxGenFails=1 aborts at one; two failures then a success resets and reaches PASS.
func TestTurnLoopBreaker(t *testing.T) {
	boom := errors.New("boom")
	always := llm.CallFunc(func(_, _ string) (string, error) { return "", boom })

	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, &LoopOptions{}, []*quest.Item{it}, always)
	var out bytes.Buffer
	if err := runTurnLoop(rt, 0, &out); err == nil {
		t.Fatal("runTurnLoop = nil, want breaker abort on persistent generation failure")
	}
	if it.State != quest.TODO || it.Tries != 0 {
		t.Fatalf("item = %s tries=%d, want TODO/0 (not burned DONE)", it.State, it.Tries)
	}
	genErrs := 0
	for _, a := range it.Log {
		if a.Kind == quest.KindGenerateError {
			genErrs++
		}
	}
	if genErrs != defaultMaxGenFails {
		t.Fatalf("generate-error attempts = %d, want %d", genErrs, defaultMaxGenFails)
	}

	it1 := &quest.Item{Key: "k", State: quest.TODO}
	rt1, _, _ := newTurnRT(t, stubDef{}, &LoopOptions{MaxGenFails: 1}, []*quest.Item{it1}, always)
	if err := runTurnLoop(rt1, 0, &bytes.Buffer{}); err == nil {
		t.Fatal("MaxGenFails=1: runTurnLoop = nil, want abort at one")
	}
	if len(it1.Log) != 1 {
		t.Fatalf("MaxGenFails=1: log = %d attempts, want 1", len(it1.Log))
	}

	n := 0
	recover := llm.CallFunc(func(_, _ string) (string, error) {
		n++
		if n <= 2 {
			return "", boom
		}
		return "good", nil
	})
	it2 := &quest.Item{Key: "k", State: quest.TODO}
	rt2, _, _ := newTurnRT(t, stubDef{}, &LoopOptions{}, []*quest.Item{it2}, recover)
	if err := runTurnLoop(rt2, 0, &bytes.Buffer{}); err != nil {
		t.Fatalf("recover: runTurnLoop: %v", err)
	}
	if it2.State != quest.PASS {
		t.Fatalf("recover item = %s, want PASS (counter reset after 2 gen errors)", it2.State)
	}
}
