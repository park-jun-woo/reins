//ff:func feature=tangeul type=helper control=sequence
//ff:what TestCountReach — 배제 순방향 그래프 도달수 고정: 다이아몬드(갑→을·병, 을→병)에서 병이 두 경로로 재방문돼 visited로 1회만 세어 2, 간선 없는 시작점은 0.

package tangeul

import "testing"

// TestCountReach: in the diamond 갑→{을,병}, 을→병 the node 병 is reached
// twice but counted once via the visited guard (reach 2); a start with no
// outgoing edge counts 0 (the loop never runs).
func TestCountReach(t *testing.T) {
	fwd := map[string][]string{"갑": {"을", "병"}, "을": {"병"}}
	if n := countReach(fwd, "갑"); n != 2 {
		t.Fatalf("countReach(갑) = %d, want 2 (병 deduped by visited)", n)
	}
	if n := countReach(fwd, "병"); n != 0 {
		t.Fatalf("countReach(병) = %d, want 0", n)
	}
}
