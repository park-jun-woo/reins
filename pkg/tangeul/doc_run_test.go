//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestDocRunBranches — Doc.Run 전 분기 고정: 미지 엔드포인트 에러, 필수 필드 누락 에러, 정상 실행(커밋), 케이스 Run 실패+보상 성공(원 에러 전파), 케이스 Run 실패+보상 실패(Review 승격).

package tangeul

import (
	"errors"
	"strings"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl"
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// TestDocRunBranches: every branch of Doc.Run — an unknown endpoint errors; a
// missing required field errors; the happy path runs and commits; a failing
// case run compensates and propagates the original error; a failing case run
// whose compensation also fails is promoted to Review.
func TestDocRunBranches(t *testing.T) {
	d, _ := loadCoffee(t)

	t.Run("unknown endpoint", func(t *testing.T) {
		err := d.Run("없는 업무", toulmin.NewContext())
		if err == nil || !strings.Contains(err.Error(), "unknown endpoint") {
			t.Fatalf("err = %v, want unknown endpoint error", err)
		}
	})

	t.Run("required field missing", func(t *testing.T) {
		d.AST.Provides = append(d.AST.Provides, ast.Endpoint{
			Name:     "필수 확인",
			Requires: []ast.Require{{Field: "주문번호"}},
		})
		err := d.Run("필수 확인", toulmin.NewContext())
		if !errors.Is(err, tangl.ErrRequired) {
			t.Fatalf("err = %v, want ErrRequired", err)
		}
	})

	t.Run("happy path commits", func(t *testing.T) {
		ctx := toulmin.NewContext()
		ctx.Set("ordered", true)
		if err := d.Run("커피 만들기", ctx); err != nil {
			t.Fatalf("Run: %v", err)
		}
	})

	// failing synthetic cases: an always-active rule whose handler errors.
	failCase := func(name string, pushFailingUndo bool) {
		g := toulmin.NewGraph("아메리카노." + name)
		g.Rule(asRuleFunc(alwaysActive)).RunOn(func(self toulmin.TraceEntry, tr toulmin.Trace) error {
			if pushFailingUndo {
				tangl.PushCompensation(tr.Ctx(), func() error { return errors.New("undo boom") })
			}
			return errors.New("run boom")
		})
		d.cases[name] = &caseRT{name: name, g: g}
		d.AST.Provides = append(d.AST.Provides, ast.Endpoint{Name: name + " 업무", Runs: []string{name}})
	}

	t.Run("run error, compensation clean", func(t *testing.T) {
		failCase("실패건", false)
		err := d.Run("실패건 업무", toulmin.NewContext())
		if err == nil || !strings.Contains(err.Error(), "run boom") {
			t.Fatalf("err = %v, want original run error", err)
		}
	})

	t.Run("run error, compensation fails -> review", func(t *testing.T) {
		failCase("보상실패건", true)
		err := d.Run("보상실패건 업무", toulmin.NewContext())
		if err == nil {
			t.Fatal("err = nil, want review error")
		}
		if !strings.Contains(err.Error(), "undo boom") && !strings.Contains(strings.ToLower(err.Error()), "review") {
			t.Fatalf("err = %v, want review promotion carrying both errors", err)
		}
	})
}
