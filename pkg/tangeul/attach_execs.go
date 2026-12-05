//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what attachExecs — gen/register_case_execs.go + render_node_exec_block.go 대응. 노드별 do/undo를 문서 순서로 합성한 RunOn 핸들러 1개(nodeRunHandler)를 붙이고, run 간선은 .Run(대상 케이스 그래프)로 붙인다. 코드젠처럼 노드 문서 순서로 순회하며, 두 부착은 같은 노드 규칙에 체이닝된다.

package tangeul

import (
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// attachExecs is the runtime counterpart of gen/register_case_execs.go plus
// render_node_exec_block.go. For each node (in case document order) that has any
// exec, it attaches a single RunOn handler composing that node's do/undo edges
// (nodeRunHandler) and/or a .Run(targetCaseGraph) for a run edge — both chained
// onto the same node rule, RunOn before Run, exactly as codegen emits them.
func attachExecs(subject string, c ast.Case, nodes map[string]*toulmin.Rule, reg *Registry, cases map[string]*caseRT) error {
	byNode := groupExecs(c.Execs)
	for _, n := range c.Nodes {
		execs, ok := byNode[n.Name]
		if !ok {
			continue
		}
		runCase, err := runTarget(c.Name, n.Name, execs)
		if err != nil {
			return err
		}
		tr := nodes[n.Name]
		if hasDoOrUndo(execs) {
			tr = tr.RunOn(nodeRunHandler(subject, c.Name, n.Name, execs, reg))
		}
		if runCase != "" {
			tr.Run(cases[runCase].g)
		}
	}
	return nil
}
