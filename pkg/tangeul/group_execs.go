//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what groupExecs — gen/group_execs_by_node.go 대응. 케이스의 Execs를 트리거 노드별로 분할하되 각 노드 안의 원래 문서 순서를 보존한다("같은 노드의 exec는 문서 순서로 발화"의 근거).

package tangeul

import "github.com/park-jun-woo/toulmin/pkg/tangl/ast"

// groupExecs partitions a case's Execs by trigger node, preserving each node's
// original relative document order (the counterpart of
// gen/group_execs_by_node.go) — the basis for "the same node's execs fire in
// document order".
func groupExecs(execs []ast.Exec) map[string][]ast.Exec {
	byNode := make(map[string][]ast.Exec)
	for _, e := range execs {
		byNode[e.Node] = append(byNode[e.Node], e)
	}
	return byNode
}
