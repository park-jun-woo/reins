//ff:func feature=cli type=helper control=sequence
//ff:what TestPredTriesExhausted — triesExhausted 술어(아이템 부재·타입 불일치→불발, Tries<기준→비활성, Tries≥기준→활성)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestPredTriesExhausted pins the exhaustion counter predicate: a missing or mistyped
// ctx item no-fires, and the ConstSpec `최대 시도` threshold decides activation.
func TestPredTriesExhausted(t *testing.T) {
	fn := predTriesExhausted().Fn
	specs := toulmin.Specs{tangeul.ConstSpec{Name: "최대 시도", Value: 3}}
	if on, _ := fn(toulmin.NewContext(), specs); on != -1.0 {
		t.Fatal("triesExhausted(absent) = true, want false")
	}
	mistyped := toulmin.NewContext()
	mistyped.Set(ctxItem, 1)
	if on, _ := fn(mistyped, specs); on != -1.0 {
		t.Fatal("triesExhausted(mistyped) = true, want false")
	}
	fresh := newTurnCtx(&quest.Item{Key: "k", State: quest.TODO, Tries: 2}, "t", false)
	if on, _ := fn(fresh, specs); on != -1.0 {
		t.Fatal("triesExhausted(Tries=2) = true, want false")
	}
	spent := newTurnCtx(&quest.Item{Key: "k", State: quest.TODO, Tries: 3}, "t", false)
	if on, _ := fn(spent, specs); on != 1.0 {
		t.Fatal("triesExhausted(Tries=3) = false, want true")
	}
}
