//ff:func feature=graph type=helper control=sequence
//ff:what TestApplySupersessionBranches — applySupersession을 직접 호출해 전 분기 고정: 빈 입력, 흡수 없음(잔존 그대로), 활성 상류가 하류를 흡수(제외), 등록순 보존.

package graph

import "testing"

// TestApplySupersessionBranches: applySupersession invoked directly — empty input
// returns empty; with no active upstream nothing is absorbed; an active upstream
// excludes its superseded downstream ids; survivor order is preserved.
func TestApplySupersessionBranches(t *testing.T) {
	g, byID := buildSupersessionGraph()
	acs := func(ids ...string) []activeCounter {
		out := make([]activeCounter, 0, len(ids))
		for _, id := range ids {
			out = append(out, activeCounter{node: byID[id]})
		}
		return out
	}
	assert := func(t *testing.T, got []activeCounter, want ...string) {
		t.Helper()
		ids := acIDs(got)
		if len(ids) != len(want) {
			t.Fatalf("got %v want %v", ids, want)
		}
		for i := range ids {
			if ids[i] != want[i] {
				t.Fatalf("got %v want %v", ids, want)
			}
		}
	}

	t.Run("empty", func(t *testing.T) {
		assert(t, g.applySupersession(nil))
	})
	t.Run("no absorption", func(t *testing.T) {
		assert(t, g.applySupersession(acs("holder")), "holder")
	})
	t.Run("free absorbs holder", func(t *testing.T) {
		assert(t, g.applySupersession(acs("holder", "free")), "free")
	})
	t.Run("fmt absorbs both, order preserved", func(t *testing.T) {
		assert(t, g.applySupersession(acs("fmt", "holder", "free")), "fmt")
	})
}
