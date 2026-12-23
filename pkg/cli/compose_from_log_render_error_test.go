//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestComposeFromLogRenderError — def.Render 실패 시 composeFromLog가 빈 (system, prompt)와 함께 에러를 그대로 전파함을 고정. 조립 재료가 없으면 어떤 부분 조립도 내지 않는다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestComposeFromLogRenderError: when def.Render fails, composeFromLog propagates the
// error with empty (system, prompt) — no partial assembly without the base prompt.
func TestComposeFromLogRenderError(t *testing.T) {
	it := &quest.Item{Key: "a", State: quest.TODO}
	system, prompt, err := composeFromLog(errDef{renderErr: true}, &LoopOptions{}, quest.New(), it)
	if err == nil {
		t.Fatal("err = nil, want render error to propagate")
	}
	if system != "" || prompt != "" {
		t.Fatalf("got (%q, %q), want empty assembly on render error", system, prompt)
	}
}
