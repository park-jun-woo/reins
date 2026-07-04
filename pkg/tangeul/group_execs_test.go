//ff:func feature=tangeul type=helper control=sequence
//ff:what TestGroupExecs — Execs를 트리거 노드별로 분할하되 노드 내 문서 순서를 보존하는지, 빈 입력은 빈 맵인지 검증한다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestGroupExecs: execs are partitioned by trigger node with each node's
// document order preserved; empty input yields an empty map.
func TestGroupExecs(t *testing.T) {
	if got := groupExecs(nil); len(got) != 0 {
		t.Fatalf("groupExecs(nil) = %v, want empty map", got)
	}

	execs := []ast.Exec{
		{Node: "가", Case: "c1", Kind: ast.RunExec},
		{Node: "나", Case: "c2", Kind: ast.RunExec},
		{Node: "가", Case: "c3", Kind: ast.RunExec},
	}
	got := groupExecs(execs)
	if len(got) != 2 {
		t.Fatalf("groups = %d, want 2", len(got))
	}
	if len(got["가"]) != 2 || got["가"][0].Case != "c1" || got["가"][1].Case != "c3" {
		t.Fatalf("가 = %+v, want [c1 c3] in document order", got["가"])
	}
	if len(got["나"]) != 1 || got["나"][0].Case != "c2" {
		t.Fatalf("나 = %+v, want [c2]", got["나"])
	}
}
