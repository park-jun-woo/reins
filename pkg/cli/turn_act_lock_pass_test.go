//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestActLockPass — PASS 잠금 액션(CtxVerdict 부재→무동작, PASS verdict→CtxNow 시각으로 quest.LockPass)을 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// TestActLockPass pins the sole PASS lock: without a CtxVerdict the action is a no-op
// (the item stays TODO), and with a PASS verdict it locks the item at the CtxNow
// instant, leaving persistence to recordAttempt.
func TestActLockPass(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	noVerdict := newTurnCtx(it, "t", false)
	if err := rt.actLockPass()(noVerdict); err != nil {
		t.Fatalf("actLockPass(no verdict) = %v, want nil", err)
	}
	if it.State != quest.TODO {
		t.Fatalf("item = %s after no-verdict lockPass, want TODO", it.State)
	}

	ctx := newTurnCtx(it, "2026-01-02T03:04:05Z", false)
	ctx.Set(tangeul.CtxVerdict, quest.Verdict{Outcome: quest.OutPass})
	if err := rt.actLockPass()(ctx); err != nil {
		t.Fatalf("actLockPass(PASS verdict) = %v, want nil", err)
	}
	if it.State != quest.PASS || it.CollectedAt != "2026-01-02T03:04:05Z" {
		t.Fatalf("item = %s at %q, want PASS at the CtxNow instant", it.State, it.CollectedAt)
	}
}
