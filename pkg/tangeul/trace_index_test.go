//ff:func feature=tangeul type=helper control=sequence
//ff:what TestTraceIndex — 노드 단축명→TraceEntry 색인 고정: 다중 워런트 trace에 중복 등장한 노드는 첫 등장이 대표값으로 남고(뒤 등장 무시), 고유 노드는 전부 담긴다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestTraceIndex: a node duplicated across warrant traces keeps its first
// occurrence (the later one is ignored); unique nodes are all indexed.
func TestTraceIndex(t *testing.T) {
	idx := traceIndex([]toulmin.EvalResult{
		{Trace: []toulmin.TraceEntry{{Name: "a", Verdict: 1}, {Name: "b"}}},
		{Trace: []toulmin.TraceEntry{{Name: "a", Verdict: 0.5}, {Name: "c"}}},
	})
	if len(idx) != 3 {
		t.Fatalf("len(idx) = %d, want 3", len(idx))
	}
	if idx["a"].Verdict != 1 {
		t.Fatalf("idx[a].Verdict = %v, want the first occurrence (1)", idx["a"].Verdict)
	}
}
