//ff:func feature=tangeul type=helper control=sequence
//ff:what TestTier1GroundNames — tier1 ground 이름 합집합 고정: 일반 롤·Needs 없는 위반 노드는 건너뛰고, 위반 노드들의 Needs를 첫 등장 순서로 중복 없이 모은다.

package tangeul

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestTier1GroundNames: general-role and no-Needs bindings are skipped; the
// violation bindings' Needs are unioned, deduplicated, in first-appearance order.
func TestTier1GroundNames(t *testing.T) {
	rt := &caseRT{binds: []NodeBind{
		{Name: "워런트", Role: ast.GeneralRule, Needs: []string{"무시됨"}},
		{Name: "로컬", Role: ast.CounterRule},
		{Name: "원격1", Role: ast.CounterRule, Needs: []string{"g1", "g2"}},
		{Name: "원격2", Role: ast.ExceptRule, Needs: []string{"g2", "g3"}},
	}}
	got := tier1GroundNames(rt)
	if want := []string{"g1", "g2", "g3"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("tier1GroundNames = %v, want %v", got, want)
	}
}
