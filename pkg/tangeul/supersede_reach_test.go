//ff:func feature=tangeul type=helper control=sequence
//ff:what TestSupersedeReach — 배제 도달수 전계산 고정: 체인 갑→을→병에서 갑=2(이행 폐포)·을=1, 나가는 간선 없는 병은 맵에 없어 기본 0.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestSupersedeReach: for the chain 갑→을→병 the map holds 갑=2 (transitive)
// and 을=1; 병 has no outgoing edge so it is absent (lookup defaults to 0).
func TestSupersedeReach(t *testing.T) {
	reach := supersedeReach([]ast.Supersede{
		{Superseder: "갑", Superseded: "을"},
		{Superseder: "을", Superseded: "병"},
	})
	if len(reach) != 2 || reach["갑"] != 2 || reach["을"] != 1 {
		t.Fatalf("reach = %v, want {갑:2 을:1}", reach)
	}
	if _, ok := reach["병"]; ok {
		t.Fatal("병 has no outgoing edge and must be absent from the map")
	}
}
