//ff:func feature=cli type=command control=iteration dimension=1 level=error
//ff:what TestTurnTickIdempotency — 틱 멱등성. 판정 불가(수동 정지 상태 재현: CtxAuto 미설정)에서 같은 ctx로 RunCase("턴 시작 가능")를 3회 반복해도 조립(def.Render)이 `한 번만` 가드로 1회만 발화함을 고정한다 — 틱 주기가 의미에 영향을 주지 않는 근거.

package cli

import (
	"testing"
	"time"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestTurnTickIdempotency pins tick idempotency: in a non-judging state (manual-stop
// reproduction, CtxAuto unset), repeating RunCase("턴 시작 가능") on the same ctx fires
// composition (def.Render) exactly once under the once guard.
func TestTurnTickIdempotency(t *testing.T) {
	n := 0
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, fakeDef{renders: &n}, nil, []*quest.Item{it}, nil)
	ctx := newTurnCtx(it, time.Now().UTC().Format(time.RFC3339), false)
	for i := 0; i < 3; i++ {
		if err := rt.doc.RunCase("턴 시작 가능", ctx); err != nil {
			t.Fatalf("tick %d: %v", i, err)
		}
	}
	if n != 1 {
		t.Fatalf("compose (Render) fired %d times, want 1 (once guard)", n)
	}
}
