//ff:func feature=cli type=helper control=sequence
//ff:what TestPredAllTerminal — allTerminal 술어(TODO 잔존→비활성, 전원 종결→활성 — 세션을 환경으로 직접 읽음)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestPredAllTerminal pins the allTerminal predicate (decision 4): it reads the
// session directly, staying inactive while a TODO item remains and activating once
// every item is terminal.
func TestPredAllTerminal(t *testing.T) {
	todo := &quest.Item{Key: "k", State: quest.TODO}
	rt, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{todo}, nil)
	fn := rt.predAllTerminal().Fn
	if on, _ := fn(toulmin.NewContext(), nil); on != -1.0 {
		t.Fatal("allTerminal(TODO remains) = true, want false")
	}
	done := &quest.Item{Key: "k", State: quest.PASS}
	rtDone, _, _ := newTurnRT(t, stubDef{}, nil, []*quest.Item{done}, nil)
	if on, _ := rtDone.predAllTerminal().Fn(toulmin.NewContext(), nil); on != 1.0 {
		t.Fatal("allTerminal(all terminal) = false, want true")
	}
}
