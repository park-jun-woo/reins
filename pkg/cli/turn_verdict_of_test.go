//ff:func feature=cli type=helper control=sequence
//ff:what TestVerdictOf — CtxVerdict 조회 삼분기(부재→false, 타입 불일치→false, 정상→quest.Verdict·true)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestVerdictOf pins the memoized-verdict lookup: an absent CtxVerdict and a mistyped
// value both report (zero, false), a stored quest.Verdict comes back with ok=true.
func TestVerdictOf(t *testing.T) {
	if _, ok := verdictOf(toulmin.NewContext()); ok {
		t.Fatal("verdictOf(absent) ok = true, want false")
	}
	mistyped := toulmin.NewContext()
	mistyped.Set(tangeul.CtxVerdict, "not a verdict")
	if _, ok := verdictOf(mistyped); ok {
		t.Fatal("verdictOf(mistyped) ok = true, want false")
	}
	ctx := toulmin.NewContext()
	ctx.Set(tangeul.CtxVerdict, quest.Verdict{Outcome: quest.OutPass})
	v, ok := verdictOf(ctx)
	if !ok || v.Outcome != quest.OutPass {
		t.Fatalf("verdictOf(set) = %v/%v, want PASS/true", v, ok)
	}
}
