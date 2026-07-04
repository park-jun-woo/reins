//ff:func feature=cli type=command control=sequence level=error
//ff:what TestTurnLoopConverge — 수렴 골든. ① FAIL 2회 후 PASS하는 fake 백엔드로 runTurnLoop → 아이템 PASS 잠금(단조 수렴). ② 영원히 FAIL(bad)이면 `최대 시도`에서 DONE 잠금 후 루프 종료 — 생성 에러가 아니라 게이트 FAIL이 try를 소비해 수렴을 만든다.

package cli

import (
	"bytes"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnLoopConverge pins convergence: ① a backend that FAILs twice then PASSes locks the
// item PASS (monotone convergence); ② a backend that always FAILs (bad) locks DONE at 최대
// 시도 and the loop ends — gate FAILs, not generation errors, consume the tries.
func TestTurnLoopConverge(t *testing.T) {
	n := 0
	flaky := llm.CallFunc(func(_, _ string) (string, error) {
		n++
		if n <= 2 {
			return "bad", nil
		}
		return "good", nil
	})
	itA := &quest.Item{Key: "k", State: quest.TODO}
	rtA, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{itA}, flaky)
	var outA bytes.Buffer
	if err := runTurnLoop(rtA, 0, &outA); err != nil {
		t.Fatalf("runTurnLoop (flaky): %v", err)
	}
	if itA.State != quest.PASS || itA.Tries != 2 {
		t.Fatalf("flaky item = %s tries=%d, want PASS/2", itA.State, itA.Tries)
	}

	alwaysBad := llm.CallFunc(func(_, _ string) (string, error) { return "bad", nil })
	itB := &quest.Item{Key: "k", State: quest.TODO}
	rtB, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{itB}, alwaysBad)
	var outB bytes.Buffer
	if err := runTurnLoop(rtB, 0, &outB); err != nil {
		t.Fatalf("runTurnLoop (alwaysBad): %v", err)
	}
	if itB.State != quest.DONE || itB.Tries != quest.MaxTries {
		t.Fatalf("alwaysBad item = %s tries=%d, want DONE/%d", itB.State, itB.Tries, quest.MaxTries)
	}
}
