//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestEngineErrVerdict — 엔진 오류의 terminal FAIL 환원 고정: Outcome=FAIL, Fact 1건이 Rule "graph"/Where "engine"/Actual <err 문자열> 관례를 지킨다.

package tangeul

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestEngineErrVerdict: an engine error reduces to a terminal FAIL with the
// single Fact convention Rule "graph" / Where "engine" / Actual <err text>.
func TestEngineErrVerdict(t *testing.T) {
	v := engineErrVerdict(errors.New("cycle detected"))
	if v.Outcome != quest.OutFail || len(v.Facts) != 1 {
		t.Fatalf("verdict = %+v, want FAIL with 1 fact", v)
	}
	f := v.Facts[0]
	if f.Rule != "graph" || f.Where != "engine" || f.Actual != "cycle detected" {
		t.Fatalf("fact = %+v, want {graph engine cycle detected}", f)
	}
}
