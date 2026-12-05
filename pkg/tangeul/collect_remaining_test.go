//ff:func feature=tangeul type=helper control=sequence
//ff:what TestCollectRemaining — 잔존 위반 수집 전 분기 고정: 일반 롤·trace 미등장·비활성·배제(Excluded) 노드는 걸러지고, 활성 && !배제 위반 노드만 문서 순서로 남는다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestCollectRemaining: a general-role node, a node absent from the trace, an
// inactive node, and an Excluded node are all filtered; only the activated
// non-excluded violation node remains.
func TestCollectRemaining(t *testing.T) {
	rt := &caseRT{binds: []NodeBind{
		{Name: "워런트", Role: ast.GeneralRule, Short: "sW"},
		{Name: "미등장", Role: ast.CounterRule, Short: "s미"},
		{Name: "비활성", Role: ast.CounterRule, Short: "s비"},
		{Name: "배제됨", Role: ast.ExceptRule, Short: "s배"},
		{Name: "잔존", Role: ast.CounterRule, Short: "s잔", ID: "r-remain"},
	}}
	results := []toulmin.EvalResult{{Trace: []toulmin.TraceEntry{
		{Name: "sW", Activated: true},
		{Name: "s비", Activated: false},
		{Name: "s배", Activated: true, Excluded: true},
		{Name: "s잔", Activated: true, Level: toulmin.Fail},
	}}}
	out := collectRemaining(rt, results)
	if len(out) != 1 {
		t.Fatalf("remaining = %d entries, want exactly 1", len(out))
	}
	if out[0].bind.ID != "r-remain" || out[0].entry.Level != toulmin.Fail {
		t.Fatalf("remaining[0] = %+v, want bind r-remain with Fail entry", out[0])
	}
}
