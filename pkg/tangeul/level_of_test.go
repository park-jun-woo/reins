//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestLevelOf — ast.Level→toulmin.Level 매핑 3분기(Fail/Review/기타→Unset)를 테이블로 검증한다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestLevelOf: the ast.Level → toulmin.Level mapping — Fail, Review, and
// everything else to Unset.
func TestLevelOf(t *testing.T) {
	cases := []struct {
		in   ast.Level
		want toulmin.Level
	}{
		{ast.LevelFail, toulmin.Fail},
		{ast.LevelReview, toulmin.Review},
		{ast.LevelUnset, toulmin.Unset},
	}
	for _, c := range cases {
		if got := levelOf(c.in); got != c.want {
			t.Fatalf("levelOf(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
