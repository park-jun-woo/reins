//ff:func feature=cli type=helper control=sequence
//ff:what TestNewTurnCtx — 턴 ctx 조립(아이템·CtxNow 적재, auto=true일 때만 CtxAuto 세움)을 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewTurnCtx pins the fresh-ctx assembly: the item and CtxNow are loaded, and
// CtxAuto is set only when auto is true (manual entry points leave it unset).
func TestNewTurnCtx(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	manual := newTurnCtx(it, "2026-01-02T03:04:05Z", false)
	if got := itemOf(manual); got != it {
		t.Fatalf("item = %v, want the loaded item", got)
	}
	if now := nowOf(manual); now != "2026-01-02T03:04:05Z" {
		t.Fatalf("now = %q, want the injected instant", now)
	}
	if _, ok := manual.Get(ctxAuto); ok {
		t.Fatal("manual ctx has CtxAuto set, want unset")
	}
	auto := newTurnCtx(it, "2026-01-02T03:04:05Z", true)
	if v, ok := auto.Get(ctxAuto); !ok || v != true {
		t.Fatalf("auto ctx CtxAuto = %v/%v, want true/present", v, ok)
	}
}
