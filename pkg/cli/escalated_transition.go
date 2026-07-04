//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what escalatedTransition — 승격 파생값이 마지막 Attempt에서 false→true로 전이했는지 판정한다. 마지막 항목을 제외한 Log(직전 턴 시점)의 파생값이 false이고 전체 Log의 파생값이 true인 턴에서만 true — "↑ escalating" 1회 출력의 결정론적·재시작 무중복 트리거.

package cli

import "github.com/park-jun-woo/reins/pkg/quest"

// escalatedTransition reports whether the Log-derived escalation flipped false→true at
// the last Attempt: escalation is absent in the Log minus its last entry (the prior
// turn's view) yet present in the full Log. It fires exactly once — the turn right after
// the triggering FAIL — so the "↑ escalating" notice prints once, deterministically and
// without a restart duplicate in the common flow.
func escalatedTransition(it *quest.Item, escalateOn map[string]bool) bool {
	n := len(it.Log)
	prev, cur := false, false
	for i, a := range it.Log {
		if !escalateOn[a.RootCause] {
			continue
		}
		cur = true
		prev = prev || i < n-1
	}
	return cur && !prev
}
