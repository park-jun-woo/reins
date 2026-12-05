//ff:func feature=cli type=helper control=sequence
//ff:what TestPredIsTodo — isTodo 술어(아이템 부재·타입 불일치→불발, TODO→활성, 종결 상태→비활성)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestPredIsTodo pins the isTodo predicate: a missing or mistyped ctx item no-fires,
// a TODO item activates, and a terminal item stays inactive.
func TestPredIsTodo(t *testing.T) {
	fn := predIsTodo().Fn
	if on, _ := fn(toulmin.NewContext(), nil); on != -1.0 {
		t.Fatal("isTodo(absent) = true, want false")
	}
	mistyped := toulmin.NewContext()
	mistyped.Set(ctxItem, "not an item")
	if on, _ := fn(mistyped, nil); on != -1.0 {
		t.Fatal("isTodo(mistyped) = true, want false")
	}
	todo := newTurnCtx(&quest.Item{Key: "k", State: quest.TODO}, "t", false)
	if on, _ := fn(todo, nil); on != 1.0 {
		t.Fatal("isTodo(TODO) = false, want true")
	}
	passed := newTurnCtx(&quest.Item{Key: "k", State: quest.PASS}, "t", false)
	if on, _ := fn(passed, nil); on != -1.0 {
		t.Fatal("isTodo(PASS) = true, want false")
	}
}
