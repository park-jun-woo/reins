//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestNodeRunHandler — 노드 exec 합성 핸들러 전 분기 고정: 무가드 do 실행·undo 보상 push(LIFO 발화)·run 간선 무시, once do는 2회 run에도 1회 발화, 확신도 게이트 미달 do는 스킵, do 에러(무가드·once 각각)는 즉시 전파. 그래프 실행은 runNodeExecs, registry 구성은 regDoUndo에 위임.

package tangeul

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestNodeRunHandler: the composed node handler — a plain do fires, an undo is
// pushed onto the compensation stack, a run edge is ignored; a once do fires
// exactly once across two runs; a certainty-gated do below threshold is
// skipped; a failing do (plain and once) propagates immediately.
func TestNodeRunHandler(t *testing.T) {
	doRef := &ast.Ref{Alias: "팔", Name: "do"}
	undoRef := &ast.Ref{Alias: "팔", Name: "undo"}

	t.Run("do, undo push, run ignored", func(t *testing.T) {
		dos, undos := 0, 0
		reg := regDoUndo(t,
			func(toulmin.Context) error { dos++; return nil },
			func(toulmin.Context) error { undos++; return nil })
		execs := []ast.Exec{
			{Kind: ast.DoExec, Func: doRef},
			{Kind: ast.UndoExec, Func: undoRef},
			{Kind: ast.RunExec, Case: "다른 케이스"},
		}
		ctx := toulmin.NewContext()
		tangl.InitCompensation(ctx)
		if err := runNodeExecs(t, reg, execs, ctx); err != nil {
			t.Fatalf("run: %v", err)
		}
		if dos != 1 || undos != 0 {
			t.Fatalf("dos=%d undos=%d, want 1/0 before compensation", dos, undos)
		}
		if err := tangl.Compensate(ctx); err != nil {
			t.Fatalf("compensate: %v", err)
		}
		if undos != 1 {
			t.Fatalf("undos=%d after compensation, want 1", undos)
		}
	})

	t.Run("once fires once across runs", func(t *testing.T) {
		dos := 0
		reg := regDoUndo(t,
			func(toulmin.Context) error { dos++; return nil },
			func(toulmin.Context) error { return nil })
		execs := []ast.Exec{{Kind: ast.DoExec, Func: doRef, Once: true}}
		ctx := toulmin.NewContext()
		for i := 0; i < 2; i++ {
			if err := runNodeExecs(t, reg, execs, ctx); err != nil {
				t.Fatalf("run %d: %v", i, err)
			}
		}
		if dos != 1 {
			t.Fatalf("once do fired %d times, want 1", dos)
		}
	})

	t.Run("certainty gate skips", func(t *testing.T) {
		dos := 0
		reg := regDoUndo(t,
			func(toulmin.Context) error { dos++; return nil },
			func(toulmin.Context) error { return nil })
		execs := []ast.Exec{{Kind: ast.DoExec, Func: doRef,
			Certainty: &ast.Certainty{Op: "above", Percent: 100}}}
		if err := runNodeExecs(t, reg, execs, toulmin.NewContext()); err != nil {
			t.Fatalf("run: %v", err)
		}
		if dos != 0 {
			t.Fatalf("gated do fired %d times, want 0", dos)
		}
	})

	t.Run("plain do error propagates", func(t *testing.T) {
		reg := regDoUndo(t,
			func(toulmin.Context) error { return errors.New("do boom") },
			func(toulmin.Context) error { return nil })
		execs := []ast.Exec{{Kind: ast.DoExec, Func: doRef}}
		if err := runNodeExecs(t, reg, execs, toulmin.NewContext()); err == nil {
			t.Fatal("plain do error: want error, got nil")
		}
	})

	t.Run("once do error propagates, no mark", func(t *testing.T) {
		calls := 0
		reg := regDoUndo(t,
			func(toulmin.Context) error { calls++; return errors.New("do boom") },
			func(toulmin.Context) error { return nil })
		execs := []ast.Exec{{Kind: ast.DoExec, Func: doRef, Once: true}}
		ctx := toulmin.NewContext()
		if err := runNodeExecs(t, reg, execs, ctx); err == nil {
			t.Fatal("once do error: want error, got nil")
		}
		// A failed once attempt is not marked — the next run retries it.
		if err := runNodeExecs(t, reg, execs, ctx); err == nil {
			t.Fatal("retried once do error: want error, got nil")
		}
		if calls != 2 {
			t.Fatalf("failed once do called %d times, want 2 (retry, no mark)", calls)
		}
	})
}
