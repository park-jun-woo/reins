//ff:func feature=tangeul type=helper control=iteration dimension=2
//ff:what traceIndex — 워런트별 EvalResult들의 trace를 훑어 노드 단축명(TraceEntry.Name)→TraceEntry 맵을 만든다(첫 등장 기준 dedup). 다중 워런트 케이스에서 같은 노드가 워런트별 trace에 중복 등장하므로 노드 단위로 한 번만 담는다 — Activated/Excluded/Level/Evidence는 ctx 결정론이라 첫 등장이 대표값. collectRemaining·collectSupersededEvents의 조회 토대.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// traceIndex scans every warrant EvalResult's trace and builds a node-short-name
// (TraceEntry.Name) → TraceEntry map, keeping the first occurrence. In a multi-warrant
// case the same node appears in several warrant traces, so it is recorded once — its
// Activated/Excluded/Level/Evidence are deterministic for a given ctx, so the first
// occurrence is representative. It is the lookup basis for collectRemaining and
// collectSupersededEvents.
func traceIndex(results []toulmin.EvalResult) map[string]toulmin.TraceEntry {
	byShort := make(map[string]toulmin.TraceEntry)
	for _, res := range results {
		for _, te := range res.Trace {
			if _, seen := byShort[te.Name]; !seen {
				byShort[te.Name] = te
			}
		}
	}
	return byShort
}
