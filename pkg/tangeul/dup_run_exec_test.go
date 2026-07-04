//ff:func feature=tangeul type=helper control=iteration dimension=2
//ff:what dupRunExec — run 간선을 가진 첫 케이스를 찾아 그 run exec를 복제해 붙인 케이스 사본과 케이스 인덱스를 돌려주는 테스트 헬퍼(노드당 RunGraph 하나 위반 유발용). run 간선이 없으면 즉시 실패.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// dupRunExec finds the first case carrying a run exec and returns its index
// plus a copy of that case with the run exec duplicated (two RunGraphs on one
// node is unsupported, so feeding the copy back triggers the runTarget error).
// It fails the test if the document has no run exec.
func dupRunExec(t *testing.T, a *ast.Document) (int, ast.Case) {
	t.Helper()
	for ci, c := range a.Cases {
		for _, e := range c.Execs {
			if e.Kind != ast.RunExec {
				continue
			}
			bad := c
			bad.Execs = append(append([]ast.Exec{}, c.Execs...), e)
			return ci, bad
		}
	}
	t.Fatal("document has no run exec to duplicate")
	return 0, ast.Case{}
}
