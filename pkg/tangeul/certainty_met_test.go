//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestCertaintyMet — 확신도 연산자 4종(above/less than/at most/at least 기본)이 percent→[-1,1] 임계 변환(50%→0) 위에서 경계 포함 여부까지 맞는지 테이블로 검증한다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestCertaintyMet: all four certainty operators against the percent→[-1,1]
// threshold mapping (50% → 0), including boundary inclusivity.
func TestCertaintyMet(t *testing.T) {
	cases := []struct {
		name    string
		op      string
		percent int
		verdict float64
		want    bool
	}{
		{"above true", "above", 50, 0.5, true},
		{"above boundary false", "above", 50, 0.0, false},
		{"less than true", "less than", 50, -0.5, true},
		{"less than boundary false", "less than", 50, 0.0, false},
		{"at most boundary true", "at most", 50, 0.0, true},
		{"at most false", "at most", 50, 0.1, false},
		{"at least (default) boundary true", "at least", 50, 0.0, true},
		{"at least false", "at least", 75, 0.4, false},
		{"unknown op falls back to at least", "??", 50, 0.0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := certaintyMet(&ast.Certainty{Op: c.op, Percent: c.percent}, c.verdict)
			if got != c.want {
				t.Fatalf("certaintyMet(%s %d%%, %v) = %v, want %v", c.op, c.percent, c.verdict, got, c.want)
			}
		})
	}
}
