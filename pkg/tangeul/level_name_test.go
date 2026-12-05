//ff:func feature=tangeul type=helper control=sequence
//ff:what TestLevelName — Level 라벨 3분기 고정: Fail→"Fail", Review→"Review", 그 외(Unset)→"Unset".

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestLevelName: the three label branches — Fail, Review, and the Unset default.
func TestLevelName(t *testing.T) {
	if got := levelName(toulmin.Fail); got != "Fail" {
		t.Fatalf("levelName(Fail) = %q, want Fail", got)
	}
	if got := levelName(toulmin.Review); got != "Review" {
		t.Fatalf("levelName(Review) = %q, want Review", got)
	}
	if got := levelName(toulmin.Unset); got != "Unset" {
		t.Fatalf("levelName(Unset) = %q, want Unset", got)
	}
}
