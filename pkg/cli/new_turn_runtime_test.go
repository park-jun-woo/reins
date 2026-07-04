//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestNewTurnRuntime — 내장 turn.md 위임 조립(newTurnRuntimeSrc(turnMD, …) 경유, doc 채워진 rt 반환)을 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewTurnRuntime pins the normal-path entry point: it delegates to
// newTurnRuntimeSrc with the embedded turn.md and returns a runtime with doc filled
// and every injected dependency wired.
func TestNewTurnRuntime(t *testing.T) {
	s := quest.New()
	rt, err := newTurnRuntime(stubDef{}, nil, s, "sp", "op", nil)
	if err != nil {
		t.Fatalf("newTurnRuntime = %v, want nil", err)
	}
	if rt.doc == nil || rt.s != s || rt.sessionPath != "sp" || rt.outPath != "op" {
		t.Fatalf("rt = %+v, want doc filled and dependencies wired", rt)
	}
}
