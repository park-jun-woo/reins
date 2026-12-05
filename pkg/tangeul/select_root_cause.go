//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what selectRootCause — 잔존 위반 노드에서 결정타(root cause)와 곁가지(siblings)를 가른다. pkg/graph.selectRootCause와 동일 규칙: 잔존 Fail 중 배제 도달수(reach) 최대가 결정타, 동률·무관계면 문서 순서 첫째(remaining이 문서 순서라 `>` 비교로 앞이 유지), 잔존 Fail 없으면(REVIEW) 첫 잔존. 결정타 외 잔존 전부(레벨 무관)가 siblings.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// selectRootCause partitions the remaining violation nodes into the root cause
// (decisive blow) and the other remaining nodes (siblings). Same rule as
// pkg/graph.selectRootCause: the remaining Fail with the greatest exclusion reach is
// the root; ties or no-relation fall back to document order (remaining is in document
// order, and the strict `>` keeps the earlier); when no remaining Fail exists (a
// REVIEW), the first remaining node is used. Every remaining node except the root —
// regardless of level — is a sibling.
func selectRootCause(rt *caseRT, remaining []remainingEntry) (root remainingEntry, siblings []remainingEntry) {
	if len(remaining) == 0 {
		return remainingEntry{}, nil
	}
	rootPos, bestReach := -1, -1
	for i, re := range remaining {
		if re.entry.Level != toulmin.Fail {
			continue
		}
		if r := rt.reach[re.bind.Name]; rootPos == -1 || r > bestReach {
			rootPos, bestReach = i, r
		}
	}
	if rootPos == -1 {
		rootPos = 0
	}
	for i, re := range remaining {
		if i != rootPos {
			siblings = append(siblings, re)
		}
	}
	return remaining[rootPos], siblings
}
