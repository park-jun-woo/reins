//ff:func feature=tangeul type=helper control=sequence
//ff:what TestRegistry — Registry 단위 검증: 술어·액션 중복 등록은 에러, 술어와 액션은 별도 네임스페이스라 같은 alias.name이 양쪽에 공존 가능하며 각각 조회된다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestRegistry(t *testing.T) {
	reg := NewRegistry()
	p := Pred{Fn: func(toulmin.Context, toulmin.Specs) (float64, any) { return 1.0, nil }}
	if err := reg.RegisterPred("a", "x", p); err != nil {
		t.Fatalf("first pred register: %v", err)
	}
	if err := reg.RegisterPred("a", "x", p); err == nil {
		t.Fatal("duplicate predicate registration should error")
	}
	act := func(toulmin.Context) error { return nil }
	if err := reg.RegisterAction("a", "x", act); err != nil {
		t.Fatalf("action register (separate namespace): %v", err)
	}
	if err := reg.RegisterAction("a", "x", act); err == nil {
		t.Fatal("duplicate action registration should error")
	}
	// Same alias.name resolves in both namespaces independently.
	if got, ok := reg.pred("a", "x"); !ok || got.ID != "a.x" {
		t.Fatalf("pred lookup: got=%+v ok=%v", got, ok)
	}
	if _, ok := reg.action("a", "x"); !ok {
		t.Fatal("action lookup should find the separately-registered action")
	}
	if _, ok := reg.pred("a", "missing"); ok {
		t.Fatal("missing pred should not resolve")
	}
}
