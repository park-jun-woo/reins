//ff:func feature=tangeul type=helper control=sequence
//ff:what nodeActive — 노드 이름이 trace에서 활성으로 판독됐는지 본다. bindOf로 노드 Short를 얻고 traceIndex 맵에서 그 엔트리의 Activated를 확인한다. 미바인딩·미등장은 비활성. collectSupersededEvents가 배제 간선의 양끝(피흡수·흡수자) 활성 여부를 판정하는 데 쓴다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// nodeActive reports whether the named node was read as activated in the trace: it
// finds the node's Short via bindOf and checks that entry's Activated in the trace
// index. An unbound or absent node is inactive. collectSupersededEvents uses it to
// judge whether both ends of an exclude edge (the absorbed node and its superseder)
// are active.
func nodeActive(rt *caseRT, idx map[string]toulmin.TraceEntry, name string) bool {
	b, ok := bindOf(rt, name)
	if !ok {
		return false
	}
	te, ok := idx[b.Short]
	return ok && te.Activated
}
