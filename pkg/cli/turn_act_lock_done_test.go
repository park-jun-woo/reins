//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestActLockDone — 방어적 DONE 잠금 액션(CtxNow 시각으로 quest.LockDone 후 세션 Save)을 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestActLockDone pins the defensive DONE lock: the action stamps quest.LockDone with
// the CtxNow instant and saves the session, reclaiming an exhausted-yet-TODO item.
func TestActLockDone(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO, Tries: quest.MaxTries}
	rt, sp, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	ctx := newTurnCtx(it, "2026-01-02T03:04:05Z", false)
	if err := rt.actLockDone()(ctx); err != nil {
		t.Fatalf("actLockDone = %v, want nil", err)
	}
	if it.State != quest.DONE || it.CollectedAt != "2026-01-02T03:04:05Z" {
		t.Fatalf("item = %s at %q, want DONE at the CtxNow instant", it.State, it.CollectedAt)
	}
	saved, err := quest.Load(sp)
	if err != nil || saved.Items[0].State != quest.DONE {
		t.Fatalf("saved session = %v/%v, want the DONE lock persisted", saved, err)
	}
}
