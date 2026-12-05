//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestCheckingFn — 검토 술어 합성 전 분기 고정: 대상 케이스 활성이면 (true, results), 비활성이면 (false, results), 대상 그래프가 사이클로 Evaluate 에러면 (false, err)를 낸다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestCheckingFn: the composed checking predicate returns (true, results) when
// the target case is active, (false, results) when inactive, and (false, err)
// when the target graph fails to evaluate (a cycle).
func TestCheckingFn(t *testing.T) {
	d, _ := loadCoffee(t)
	fn := checkingFn(d.cases, "서빙 가능")

	ctx := toulmin.NewContext()
	ctx.Set("complete", true)
	ok, ev := fn(ctx, nil)
	if ok != 1.0 {
		t.Fatalf("active target: ok=false want true (evidence %v)", ev)
	}
	if _, isResults := ev.([]toulmin.EvalResult); !isResults {
		t.Fatalf("active target: evidence %T, want []toulmin.EvalResult", ev)
	}

	ok, ev = fn(toulmin.NewContext(), nil)
	if ok != -1.0 {
		t.Fatalf("inactive target: ok=true want false (evidence %v)", ev)
	}
	if _, isResults := ev.([]toulmin.EvalResult); !isResults {
		t.Fatalf("inactive target: evidence %T, want []toulmin.EvalResult", ev)
	}

	// Error branch: a 2-cycle makes toulmin's Evaluate fail.
	g := toulmin.NewGraph("cyc")
	a := g.Rule(asRuleFunc(alwaysActive)).With(ConstSpec{Name: "a"})
	b := g.Counter(asRuleFunc(alwaysActive)).With(ConstSpec{Name: "b"})
	a.Attacks(b)
	b.Attacks(a)
	bad := checkingFn(map[string]*caseRT{"cyc": {name: "cyc", g: g}}, "cyc")
	ok, ev = bad(toulmin.NewContext(), nil)
	if ok != -1.0 {
		t.Fatal("cyclic target: ok=true want false")
	}
	if _, isErr := ev.(error); !isErr {
		t.Fatalf("cyclic target: evidence %T, want error", ev)
	}
}
