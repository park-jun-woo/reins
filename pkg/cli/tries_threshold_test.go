//ff:func feature=cli type=helper control=sequence
//ff:what TestTriesThreshold — ConstSpec `최대 시도` 정수면 그 값, 비정수·부재면 quest.MaxTries 폴백을 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/reins/pkg/tangeul"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestTriesThreshold pins the threshold extraction: an integer ConstSpec `최대 시도`
// returns its value, while a non-integer value or an absent definition falls back to
// quest.MaxTries.
func TestTriesThreshold(t *testing.T) {
	got := triesThreshold(toulmin.Specs{tangeul.ConstSpec{Name: "최대 시도", Value: 5}})
	if got != 5 {
		t.Fatalf("triesThreshold(int spec) = %d, want 5", got)
	}
	got = triesThreshold(toulmin.Specs{tangeul.ConstSpec{Name: "최대 시도", Value: "몇"}})
	if got != quest.MaxTries {
		t.Fatalf("triesThreshold(non-int spec) = %d, want %d", got, quest.MaxTries)
	}
	if got = triesThreshold(toulmin.Specs{}); got != quest.MaxTries {
		t.Fatalf("triesThreshold(absent) = %d, want %d", got, quest.MaxTries)
	}
}
