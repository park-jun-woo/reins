//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestBreakerCount — 차단기 계수 삼분기(한도 미달→nil, 한도 도달+원인→%w 래핑 에러, 원인 없음→일반 에러)를 고정한다.

package cli

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestBreakerCount pins the circuit-breaker counter: below the limit it returns nil,
// at the limit it aborts with an error wrapping the cause (errors.Is-visible), and a
// nil cause yields the plain abort error.
func TestBreakerCount(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, &LoopOptions{MaxGenFails: 2}, []*quest.Item{it}, nil)
	consec := 0
	if err := rt.breakerCount(it, "generation failure", nil, &consec); err != nil || consec != 1 {
		t.Fatalf("breakerCount(below) = %v consec=%d, want nil/1", err, consec)
	}
	cause := errors.New("backend down")
	err := rt.breakerCount(it, "generation failure", cause, &consec)
	if err == nil || !errors.Is(err, cause) {
		t.Fatalf("breakerCount(at limit, cause) = %v, want an error wrapping the cause", err)
	}
	consec = 1
	if err := rt.breakerCount(it, "judgment miss", nil, &consec); err == nil {
		t.Fatal("breakerCount(at limit, nil cause) = nil, want the plain abort error")
	}
}
