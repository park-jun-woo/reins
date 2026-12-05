//ff:func feature=cli type=helper control=sequence
//ff:what TestStrOf — 문자열 ctx 조회 삼분기(부재→false, 타입 불일치→false, 정상→값·true)를 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestStrOf pins the shared string lookup: an absent key and a mistyped value both
// report ("", false), a stored string comes back with ok=true.
func TestStrOf(t *testing.T) {
	if s, ok := strOf(toulmin.NewContext(), ctxPrompt); ok || s != "" {
		t.Fatalf("strOf(absent) = %q/%v, want \"\"/false", s, ok)
	}
	mistyped := toulmin.NewContext()
	mistyped.Set(ctxPrompt, 42)
	if s, ok := strOf(mistyped, ctxPrompt); ok || s != "" {
		t.Fatalf("strOf(mistyped) = %q/%v, want \"\"/false", s, ok)
	}
	ctx := toulmin.NewContext()
	ctx.Set(ctxPrompt, "p")
	if s, ok := strOf(ctx, ctxPrompt); !ok || s != "p" {
		t.Fatalf("strOf(set) = %q/%v, want \"p\"/true", s, ok)
	}
}
