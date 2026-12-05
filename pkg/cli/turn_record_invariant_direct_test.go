//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestRecordInvariantDirect — 기록 불변식 삼분기(verdict 부재→nil, verdict+기록 마크→nil, verdict만 있고 마크 없음→위반 에러)를 고정한다.

package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestRecordInvariantDirect pins recordInvariant's three branches: no verdict passes,
// a verdict with the CtxRecorded mark passes, and a verdict without the mark is the
// invariant violation (decision 1's double guarantee).
func TestRecordInvariantDirect(t *testing.T) {
	if err := recordInvariant(toulmin.NewContext()); err != nil {
		t.Fatalf("recordInvariant(no verdict) = %v, want nil", err)
	}
	recorded := toulmin.NewContext()
	recorded.Set(tangeul.CtxVerdict, quest.Verdict{Outcome: quest.OutFail})
	recorded.Set(ctxRecorded, true)
	if err := recordInvariant(recorded); err != nil {
		t.Fatalf("recordInvariant(verdict+mark) = %v, want nil", err)
	}
	bare := toulmin.NewContext()
	bare.Set(tangeul.CtxVerdict, quest.Verdict{Outcome: quest.OutFail})
	err := recordInvariant(bare)
	if err == nil || !strings.Contains(err.Error(), "invariant") {
		t.Fatalf("recordInvariant(verdict only) = %v, want the invariant violation", err)
	}
}
