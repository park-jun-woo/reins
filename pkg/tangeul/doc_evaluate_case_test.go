//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestDocEvaluateCase — EvaluateCase의 두 분기 고정: 알려진 케이스는 trace 포함 평가 결과를, 미지 케이스명은 에러를 낸다.

package tangeul

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestDocEvaluateCase: a known case evaluates (with trace) and an unknown case
// name surfaces an error.
func TestDocEvaluateCase(t *testing.T) {
	d, _ := loadCoffee(t)

	ctx := toulmin.NewContext()
	ctx.Set("complete", true)
	results, err := d.EvaluateCase("서빙 가능", ctx)
	if err != nil {
		t.Fatalf("EvaluateCase: %v", err)
	}
	if !CaseActive(results) {
		t.Fatalf("results = %v, want active case", results)
	}

	if _, err := d.EvaluateCase("없는 케이스", toulmin.NewContext()); err == nil {
		t.Fatal("unknown case: want error, got nil")
	} else if !strings.Contains(err.Error(), "unknown case") {
		t.Fatalf("err = %v, want unknown case error", err)
	}
}
