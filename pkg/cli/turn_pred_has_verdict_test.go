//ff:func feature=cli type=helper control=sequence
//ff:what TestPredHasVerdict — hasVerdict 술어(CtxVerdict 부재→비활성, 존재→활성 — FAIL도 기록 대상)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestPredHasVerdict pins the hasVerdict predicate (decision 1): no CtxVerdict means
// inactive (next's natural stop), while any verdict — including FAIL — activates it.
func TestPredHasVerdict(t *testing.T) {
	fn := predHasVerdict().Fn
	if on, _ := fn(toulmin.NewContext(), nil); on != -1.0 {
		t.Fatal("hasVerdict(absent) = true, want false")
	}
	ctx := toulmin.NewContext()
	ctx.Set(tangeul.CtxVerdict, quest.Verdict{Outcome: quest.OutFail})
	if on, _ := fn(ctx, nil); on != 1.0 {
		t.Fatal("hasVerdict(FAIL verdict) = false, want true")
	}
}
