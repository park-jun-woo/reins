//ff:func feature=tangeul type=helper control=sequence
//ff:what loadCoffee — 커피 픽스처(testdata/coffee-ko.md)를 술어/액션 registry와 함께 로드하는 테스트 헬퍼. 센서 등록은 registerCoffeeSensors, 팔 등록은 registerCoffeeArms에 위임하고 기록 액션(CoffeeStatus)만 직접 등록한다. boolPred/coffeeCounts 동반.

package tangeul

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// loadCoffee loads the coffee fixture with a fully wired registry: sensor
// predicates read ctx bool keys; arm/log actions increment closure-captured
// counters so tick idempotency can be measured.
func loadCoffee(t *testing.T) (*Doc, *coffeeCounts) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", "coffee-ko.md"))
	if err != nil {
		t.Fatal(err)
	}
	reg := NewRegistry()
	registerCoffeeSensors(t, reg)
	c := &coffeeCounts{}
	registerCoffeeArms(t, reg, c)
	if err := reg.RegisterAction("기록", "CoffeeStatus", func(_ toulmin.Context) error { c.coffeeStatus++; return nil }); err != nil {
		t.Fatal(err)
	}
	d, err := Load(src, "coffee-ko.md", reg)
	if err != nil {
		t.Fatalf("load coffee: %v", err)
	}
	return d, c
}
