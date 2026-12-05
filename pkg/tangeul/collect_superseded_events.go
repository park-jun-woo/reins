//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what collectSupersededEvents — 흡수된 곁가지 이벤트를 케이스의 `배제한다` 간선(문서 순서)에서 복원한다. 각 간선에 대해 피흡수 노드가 활성이고 흡수자도 활성이면 supersededEvent(absorbed=피흡수 ID, by=흡수자 ID)로 기록하되, 같은 피흡수는 처음 만난 흡수자 한 번만 잡는다(dedup). 공략집 렌더 전용 부산물 — 판정 집계와 무관.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// collectSupersededEvents reconstructs the absorbed side-branch events from the case's
// `excludes` edges (in document order). For each edge, if the absorbed node is active
// and its superseder is also active, it records a supersededEvent (absorbed=absorbed
// ID, by=superseder ID), keeping only the first superseder met for a given absorbed
// node (dedup). It is a render-only by-product — unrelated to verdict aggregation.
func collectSupersededEvents(rt *caseRT, idx map[string]toulmin.TraceEntry) []supersededEvent {
	seen := make(map[string]bool)
	var out []supersededEvent
	for _, e := range rt.super {
		if seen[e.Superseded] {
			continue
		}
		if !nodeActive(rt, idx, e.Superseded) || !nodeActive(rt, idx, e.Superseder) {
			continue
		}
		seen[e.Superseded] = true
		ab, _ := bindOf(rt, e.Superseded)
		by, _ := bindOf(rt, e.Superseder)
		out = append(out, supersededEvent{absorbed: ab.ID, by: by.ID})
	}
	return out
}
