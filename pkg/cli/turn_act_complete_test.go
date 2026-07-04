//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestActComplete — 생성 액션(성공→CtxSubmission 적재, 백엔드 에러→*GenerateError 래핑)을 고정한다.

package cli

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/llm"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestActComplete pins the L0 generation action: a successful backend call stores the
// output under CtxSubmission, and a backend error comes back wrapped as *GenerateError
// so the tick driver can catch it via errors.As.
func TestActComplete(t *testing.T) {
	it := &quest.Item{Key: "k", State: quest.TODO}
	ok := llm.CallFunc(func(system, user string) (string, error) { return "payload", nil })
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, ok)
	ctx := newTurnCtx(it, "t", true)
	if err := rt.actComplete()(ctx); err != nil {
		t.Fatalf("actComplete(ok backend) = %v, want nil", err)
	}
	if s, ok := strOf(ctx, ctxSubmission); !ok || s != "payload" {
		t.Fatalf("submission = %q/%v, want \"payload\"/true", s, ok)
	}

	boom := errors.New("backend down")
	bad := llm.CallFunc(func(system, user string) (string, error) { return "", boom })
	rtBad, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{it}, bad)
	err := rtBad.actComplete()(newTurnCtx(it, "t", true))
	var ge *GenerateError
	if !errors.As(err, &ge) || ge.Err != boom {
		t.Fatalf("actComplete(bad backend) = %v, want *GenerateError wrapping the cause", err)
	}
}
