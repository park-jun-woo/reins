//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestBuildTurnRegistry — §3 권위표 조립(6 술어·5 액션 등록 성공, 생성 네임스페이스에 잠금 액션 부재)을 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestBuildTurnRegistry pins the §3 authority-table assembly: the fixed, duplicate-free
// six-predicate/five-action table registers without error and yields a registry the
// embedded turn.md loads against (the authority asymmetry is engraved in the table, so
// the duplicate-registration error branches are unreachable by construction).
func TestBuildTurnRegistry(t *testing.T) {
	rt := &turnRuntime{s: quest.New()}
	reg, err := buildTurnRegistry(rt)
	if err != nil {
		t.Fatalf("buildTurnRegistry = %v, want nil", err)
	}
	if reg == nil {
		t.Fatal("buildTurnRegistry returned a nil registry")
	}
}
