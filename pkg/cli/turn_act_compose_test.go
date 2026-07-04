//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestActCompose — 조립 액션(성공→CtxSystem/CtxPrompt 적재, Render 에러→전파)을 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestActCompose pins the compose action: a successful composeFromLog stores system
// and prompt under CtxSystem/CtxPrompt, and a Render error propagates as-is.
func TestActCompose(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, nil)
	ctx := newTurnCtx(it, "t", false)
	if err := rt.actCompose()(ctx); err != nil {
		t.Fatalf("actCompose(stubDef) = %v, want nil", err)
	}
	if _, ok := strOf(ctx, ctxSystem); !ok {
		t.Fatal("CtxSystem not set after compose")
	}
	if p, ok := strOf(ctx, ctxPrompt); !ok || p != "render:k" {
		t.Fatalf("CtxPrompt = %q/%v, want \"render:k\"/true", p, ok)
	}

	rtErr, _, _ := newTurnRT(t, errDef{renderErr: true}, nil, []*quest.Item{it}, nil)
	if err := rtErr.actCompose()(newTurnCtx(it, "t", false)); err == nil {
		t.Fatal("actCompose(render error) = nil, want the propagated error")
	}
}
