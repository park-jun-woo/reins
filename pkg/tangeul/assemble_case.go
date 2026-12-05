//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what assembleCase — gen/render_case.go의 런타임 미러(노드/간선까지). 케이스당 *toulmin.Graph 하나: ① 노드를 문서 순서로 Rule/Counter/Except 등록(nodeFn으로 Using→registry / Checking→checkingFn / bare→alwaysActive 해석), nodeSpec+ConstSpec을 specs로 모아 With로 붙여 ruleID를 유일화하고 그 specs로 nodeShortName(trace 매칭 키)을 미리 계산, Qualifier·Level 부착, ② Attacks(무효다), ③ Supersedes(배제한다). super(배제 간선)·reach(배제 이행 폐포)를 caseRT에 실어 Phase002 판정 환원에 넘긴다. exec 부착은 상위 assemble의 2패스가 담당.

package tangeul

import (
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// assembleCase is the runtime mirror of gen/render_case.go up to nodes and edges. It
// builds one *toulmin.Graph for the case: ① register each node in document order via
// Rule/Counter/Except (nodeFn resolves using→registry, checking→checkingFn,
// bare→alwaysActive), gather the nodeSpec+ConstSpecs into a specs slice attached via
// With to keep the ruleID distinct, precompute nodeShortName (the trace-matching key)
// from those specs, then attach Qualifier/Level; ② Attacks (don't) edges;
// ③ Supersedes (excludes) edges. It hands super (the exclude edges) and reach (their
// transitive closure) to the caseRT for Phase002's verdict reduction. Exec attachment
// is the caller's second pass.
func assembleCase(a *ast.Document, c ast.Case, reg *Registry, cases map[string]*caseRT) (*caseRT, error) {
	g := toulmin.NewGraph(a.Subject + "." + c.Name)
	nodes := make(map[string]*toulmin.Rule, len(c.Nodes))
	binds := make([]NodeBind, 0, len(c.Nodes))
	for _, n := range c.Nodes {
		fn, id, needs := nodeFn(cases, n, reg)
		rf := asRuleFunc(fn)
		var tr *toulmin.Rule
		switch n.Role {
		case ast.CounterRule:
			tr = g.Counter(rf)
		case ast.ExceptRule:
			tr = g.Except(rf)
		default:
			tr = g.Rule(rf)
		}
		specs := []toulmin.Spec{nodeSpec{Case: c.Name, Node: n.Name}}
		for _, term := range n.With {
			specs = append(specs, constSpecOf(a, term))
		}
		for _, s := range specs {
			tr = tr.With(s)
		}
		if n.Qualified != nil {
			tr = tr.Qualifier(*n.Qualified)
		}
		if n.Level != ast.LevelUnset {
			tr = tr.Level(levelOf(n.Level))
		}
		nodes[n.Name] = tr
		binds = append(binds, NodeBind{Name: n.Name, ID: id, Needs: needs, Role: n.Role, Short: nodeShortName(rf, specs)})
	}
	for _, at := range c.Attacks {
		nodes[at.Attacker].Attacks(nodes[at.Target])
	}
	for _, sp := range c.Supersedes {
		nodes[sp.Superseder].Supersedes(nodes[sp.Superseded])
	}
	return &caseRT{name: c.Name, g: g, nodes: nodes, binds: binds, super: c.Supersedes, reach: supersedeReach(c.Supersedes)}, nil
}
