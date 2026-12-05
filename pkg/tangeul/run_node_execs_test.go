//ff:func feature=tangeul type=helper control=sequence
//ff:what runNodeExecs — 항진 규칙 하나에 nodeRunHandler(주제.케이스.노드)를 부착한 그래프를 만들어 주어진 ctx로 1회 Run하는 테스트 헬퍼(TestNodeRunHandler에서 추출).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// runNodeExecs builds a one-rule graph whose tautology node carries the
// composed nodeRunHandler for the given execs, then runs it once with ctx
// (extracted from TestNodeRunHandler).
func runNodeExecs(t *testing.T, reg *Registry, execs []ast.Exec, ctx toulmin.Context) error {
	t.Helper()
	g := toulmin.NewGraph("주제.케이스")
	g.Rule(asRuleFunc(alwaysActive)).RunOn(nodeRunHandler("주제", "케이스", "노드", execs, reg))
	_, _, err := g.Run(ctx)
	return err
}
