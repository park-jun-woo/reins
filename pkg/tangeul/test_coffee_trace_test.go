//ff:func feature=tangeul type=helper control=sequence
//ff:what TestCoffeeGoldenTrace — 같은 문서+같은 ctx의 EvaluateCase가 결정론적임을 고정한다: 2회 호출 결과(워런트별 Verdict + Trace의 Name/Role/Activated/Excluded/Level)가 DeepEqual. 아울러 저온(예외)이 활성이면 추출 완료 워런트가 무효화됨을 판정으로 확인한다.

package tangeul

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestCoffeeGoldenTrace(t *testing.T) {
	d, _ := loadCoffee(t)

	ctx := toulmin.NewContext()
	ctx.Set("complete", true)
	ctx.Set("tempLow", false)
	r1, err := d.EvaluateCase("서빙 가능", ctx)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := d.EvaluateCase("서빙 가능", ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r1, r2) {
		t.Fatalf("EvaluateCase not deterministic:\n%+v\n%+v", r1, r2)
	}
	if !CaseActive(r1) {
		t.Fatalf("추출 완료 should be active when complete && !tempLow: %+v", r1)
	}
	if len(r1) == 0 || len(r1[0].Trace) == 0 {
		t.Fatalf("expected a warrant result carrying a trace: %+v", r1)
	}

	// 저온 (except) active → 추출 완료 defeated.
	low := toulmin.NewContext()
	low.Set("complete", true)
	low.Set("tempLow", true)
	r3, err := d.EvaluateCase("서빙 가능", low)
	if err != nil {
		t.Fatal(err)
	}
	if CaseActive(r3) {
		t.Fatalf("저온 (except) should defeat 추출 완료: %+v", r3)
	}
}
