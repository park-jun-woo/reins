//ff:func feature=tangeul type=helper control=sequence
//ff:what TestCollectSupersededEvents — 흡수 이벤트 복원 전 분기 고정: 양끝 활성 간선만 (absorbed ID, by ID)로 기록, 같은 피흡수의 둘째 간선은 dedup, 피흡수 비활성·흡수자 비활성 간선은 제외.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestCollectSupersededEvents: only the edge with both ends active is
// recorded (absorbed/by rule IDs); a second superseder of the same absorbed
// node dedups; an inactive absorbed node and an inactive superseder are skipped.
func TestCollectSupersededEvents(t *testing.T) {
	rt := &caseRT{
		binds: []NodeBind{
			{Name: "갑", ID: "iA", Short: "sA"}, {Name: "을", ID: "iB", Short: "sB"},
			{Name: "병", ID: "iC", Short: "sC"}, {Name: "정", ID: "iD", Short: "sD"},
			{Name: "무", ID: "iE", Short: "sE"},
		},
		super: []ast.Supersede{
			{Superseder: "갑", Superseded: "을"}, // both active → recorded
			{Superseder: "병", Superseded: "을"}, // 을 already seen → dedup
			{Superseder: "갑", Superseded: "정"}, // absorbed inactive → skipped
			{Superseder: "무", Superseded: "병"}, // superseder inactive → skipped
		},
	}
	idx := map[string]toulmin.TraceEntry{
		"sA": {Activated: true}, "sB": {Activated: true},
		"sC": {Activated: true}, "sD": {Activated: false},
	}
	out := collectSupersededEvents(rt, idx)
	if len(out) != 1 {
		t.Fatalf("events = %+v, want exactly 1", out)
	}
	if out[0] != (supersededEvent{absorbed: "iB", by: "iA"}) {
		t.Fatalf("event = %+v, want {absorbed iB by iA}", out[0])
	}
}
