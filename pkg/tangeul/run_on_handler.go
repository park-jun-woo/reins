//ff:func feature=tangeul type=helper control=sequence
//ff:what nodeRunHandler — gen/write_node_execs.go + render_do_statement.go + write_undo_push.go 대응. 노드의 do/undo를 문서 순서로 실행하는 NodeHandler를 만든다. do: 확신도 게이트→(once면 OnceDone→action→OnceMark, 성공 후에만 Mark)→에러 즉시 반환. undo: do 성공 직후 보상 스택에 push(LIFO). once 인덱스는 확신도 게이트와 무관하게 모든 do를 0-based로 센다.

package tangeul

import (
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// nodeRunHandler builds the NodeHandler that fires a node's do/undo edges in
// document order (the runtime counterpart of gen/write_node_execs.go,
// render_do_statement.go, and write_undo_push.go). A do is optionally certainty-
// gated on self.Verdict, then — if once — guarded by OnceDone/OnceMark with the
// mark consumed only after the action succeeds (a failed or gated attempt is
// retried next tick); its error returns immediately. An undo is pushed onto the
// compensation stack (LIFO) right after the preceding dos have run. The once
// index counts every do (0-based) regardless of the certainty gate.
func nodeRunHandler(subject, caseName, nodeName string, execs []ast.Exec, reg *Registry) toulmin.NodeHandler {
	return func(self toulmin.TraceEntry, t toulmin.Trace) error {
		ctx := t.Ctx()
		doIdx := 0
		for _, e := range execs {
			switch e.Kind {
			case ast.DoExec:
				key := onceKey(subject, caseName, nodeName, doIdx)
				doIdx++
				if e.Certainty != nil && !certaintyMet(e.Certainty, self.Verdict) {
					continue
				}
				do, _ := reg.action(e.Func.Alias, e.Func.Name)
				if e.Once {
					if !tangl.OnceDone(ctx, key) {
						if err := do(ctx); err != nil {
							return err
						}
						tangl.OnceMark(ctx, key)
					}
				} else {
					if err := do(ctx); err != nil {
						return err
					}
				}
			case ast.UndoExec:
				undo, _ := reg.action(e.Func.Alias, e.Func.Name)
				tangl.PushCompensation(ctx, func() error { return undo(ctx) })
			}
		}
		return nil
	}
}
