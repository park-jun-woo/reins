//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what runTarget — gen/run_target.go 대응. 노드의 run 간선이 진행하는 단일 케이스명을 반환한다(없으면 ""). 한 노드에 run 간선이 둘 이상이면 에러 — 엔진은 노드당 RunGraph 하나만 붙인다.

package tangeul

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// runTarget returns the single case name a node's run edge Runs, or "" if it has
// none (the counterpart of gen/run_target.go). More than one run on the same
// node is an error — the engine attaches at most one RunGraph per node.
func runTarget(caseName, nodeName string, execs []ast.Exec) (string, error) {
	target := ""
	for _, e := range execs {
		if e.Kind != ast.RunExec {
			continue
		}
		if target != "" {
			return "", fmt.Errorf("tangeul: case %q node %q has more than one `run` edge; unsupported (one RunGraph per node)", caseName, nodeName)
		}
		target = e.Case
	}
	return target, nil
}
