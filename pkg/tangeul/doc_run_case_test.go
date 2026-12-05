//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestDocRunCase — RunCase의 두 분기 고정: 알려진 케이스는 run 모드로 실행(에러 nil), 미지 케이스명은 에러를 낸다.

package tangeul

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestDocRunCase: a known case runs (nil error) and an unknown case name
// surfaces an error.
func TestDocRunCase(t *testing.T) {
	d, c := loadCoffee(t)

	ctx := toulmin.NewContext()
	ctx.Set("ordered", true)
	if err := d.RunCase("컵 놓기 가능", ctx); err != nil {
		t.Fatalf("RunCase: %v", err)
	}
	if c.placeCup != 1 {
		t.Fatalf("placeCup fired %d times, want 1", c.placeCup)
	}

	err := d.RunCase("없는 케이스", toulmin.NewContext())
	if err == nil || !strings.Contains(err.Error(), "unknown case") {
		t.Fatalf("err = %v, want unknown case error", err)
	}
}
