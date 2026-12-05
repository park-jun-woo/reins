//ff:type feature=tangeul type=model
//ff:what remainingEntry — 판정에 잔존한 위반 노드 1건. bind(노드 바인딩 메타 — ID/Name/Role)와 entry(그 노드의 toulmin TraceEntry — Activated·!Excluded로 확정, Level·Evidence 회수원)를 묶는다. pkg/graph의 activeCounter 대응(집계·RootCause·공략집 입력). 배제가 toulmin TraceEntry.Excluded로 이미 계산돼 오므로 reins-side supersession 맵이 불필요하다.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// remainingEntry is one violation node that survived into the verdict: it pairs the
// node's binding metadata (bind — ID/Name/Role) with its toulmin TraceEntry (entry —
// established Activated and not Excluded, the source of Level and Evidence). It is the
// counterpart of pkg/graph's activeCounter (the input to aggregation, root-cause
// selection, and the walkthrough). Exclusion arrives precomputed in
// TraceEntry.Excluded, so no reins-side supersession map is needed.
type remainingEntry struct {
	bind  NodeBind
	entry toulmin.TraceEntry
}
