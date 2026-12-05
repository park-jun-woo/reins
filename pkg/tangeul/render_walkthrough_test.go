//ff:func feature=tangeul type=helper control=sequence
//ff:what TestRenderWalkthrough — 공략집 서사 4요소 고정: 결정타 줄(ID·레벨)과 그 Fact, 곁가지(잔존) 줄, superseded 한 줄, "뒤집으려면 결정타 해소" 다음 행동이 모두 담긴다.

package tangeul

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestRenderWalkthrough: the narrative carries the root-cause line (ID and
// level) with its Fact, one side-branch line per sibling, the superseded
// side-branch line, and the "clear the root" next action.
func TestRenderWalkthrough(t *testing.T) {
	rt := &caseRT{
		binds: []NodeBind{{Name: "갑", ID: "iA", Short: "sA"}, {Name: "을", ID: "iB", Short: "sB"}},
		super: []ast.Supersede{{Superseder: "갑", Superseded: "을"}},
	}
	root := remainingEntry{
		bind:  NodeBind{ID: "root-rule"},
		entry: toulmin.TraceEntry{Level: toulmin.Fail, Evidence: toulmin.Fact{Where: "w", Expected: "e", Actual: "a"}},
	}
	sib := remainingEntry{bind: NodeBind{ID: "sib-rule"}, entry: toulmin.TraceEntry{Level: toulmin.Review}}
	idx := map[string]toulmin.TraceEntry{"sA": {Activated: true}, "sB": {Activated: true}}

	out := renderWalkthrough(rt, quest.OutFail, root, []remainingEntry{sib}, idx)
	if !strings.Contains(out, "root cause = root-rule") || !strings.Contains(out, "Fail") {
		t.Fatalf("missing root-cause line:\n%s", out)
	}
	if !strings.Contains(out, `where=w expected="e" actual="a"`) {
		t.Fatalf("missing root fact line:\n%s", out)
	}
	if !strings.Contains(out, "+ sib-rule: remaining side-branch") {
		t.Fatalf("missing sibling line:\n%s", out)
	}
	if !strings.Contains(out, "iB: superseded by iA") {
		t.Fatalf("missing superseded line:\n%s", out)
	}
	if !strings.Contains(out, "clear root-rule") {
		t.Fatalf("missing next-action line:\n%s", out)
	}
}
