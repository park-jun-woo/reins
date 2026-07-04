//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what TestCodegenEquivalence — 조립 동등성(코드젠 교차 검증). 커피 `서빙 가능` 케이스를 런타임 Load로 조립한 그래프와 참조 그래프(refServingGraph)가 (complete, tempLow) 진리표 전체에서 같은 활성 집합을 낸다. 런타임 미러가 코드젠 토폴로지와 동치임을 고정한다.

package tangeul

import "testing"

// TestCodegenEquivalence: the runtime-assembled `서빙 가능` graph and the
// hand-written codegen reference graph produce the same active set over the
// full (complete, tempLow) truth table.
func TestCodegenEquivalence(t *testing.T) {
	d, _ := loadCoffee(t)
	ref := refServingGraph()

	table := []struct{ complete, low bool }{
		{false, false}, {false, true}, {true, false}, {true, true},
	}
	for _, tc := range table {
		got, err := d.EvaluateCase("서빙 가능", coffeeServingCtx(tc.complete, tc.low))
		if err != nil {
			t.Fatalf("runtime evaluate (complete=%v low=%v): %v", tc.complete, tc.low, err)
		}
		want, err := ref.Evaluate(coffeeServingCtx(tc.complete, tc.low))
		if err != nil {
			t.Fatalf("reference evaluate (complete=%v low=%v): %v", tc.complete, tc.low, err)
		}
		if CaseActive(got) != CaseActive(want) {
			t.Fatalf("active set mismatch (complete=%v low=%v): runtime=%v codegen=%v",
				tc.complete, tc.low, CaseActive(got), CaseActive(want))
		}
	}
}
