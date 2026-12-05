//ff:func feature=cli type=helper control=sequence
//ff:what TestNowOf — CtxNow 판독(정상 문자열→그 값, 부재·비문자열·빈 문자열→현재 UTC RFC3339 폴백)을 고정한다.

package cli

import (
	"testing"
	"time"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestNowOf pins the CtxNow read: a non-empty string comes back as-is, while an
// absent key, a mistyped value, and an empty string all fall back to a parseable
// current UTC RFC3339 instant.
func TestNowOf(t *testing.T) {
	ctx := toulmin.NewContext()
	ctx.Set(ctxNow, "2026-01-02T03:04:05Z")
	if got := nowOf(ctx); got != "2026-01-02T03:04:05Z" {
		t.Fatalf("nowOf(set) = %q, want the injected instant", got)
	}
	if _, err := time.Parse(time.RFC3339, nowOf(toulmin.NewContext())); err != nil {
		t.Fatalf("nowOf(absent) not RFC3339: %v", err)
	}
	mistyped := toulmin.NewContext()
	mistyped.Set(ctxNow, 7)
	if _, err := time.Parse(time.RFC3339, nowOf(mistyped)); err != nil {
		t.Fatalf("nowOf(mistyped) not RFC3339: %v", err)
	}
	empty := toulmin.NewContext()
	empty.Set(ctxNow, "")
	if _, err := time.Parse(time.RFC3339, nowOf(empty)); err != nil {
		t.Fatalf("nowOf(empty) not RFC3339: %v", err)
	}
}
