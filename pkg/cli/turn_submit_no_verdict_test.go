//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestSubmitNoVerdict — 판정 불발 에러 조립 삼분기(CtxGateErr의 error→그대로 승격, 비error 값·부재→judgment-miss 에러)를 고정한다.

package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestSubmitNoVerdict pins the no-verdict error assembly: a stored CtxGateErr error is
// promoted as-is, while a mistyped CtxGateErr value and an absent key both reduce to
// the judgment-miss error.
func TestSubmitNoVerdict(t *testing.T) {
	gateErr := errors.New("prepare boom")
	ctx := toulmin.NewContext()
	ctx.Set(ctxGateErr, gateErr)
	if err := submitNoVerdict(ctx, "k"); err != gateErr {
		t.Fatalf("submitNoVerdict(error evidence) = %v, want the promoted error", err)
	}
	mistyped := toulmin.NewContext()
	mistyped.Set(ctxGateErr, "not an error")
	err := submitNoVerdict(mistyped, "k")
	if err == nil || !strings.Contains(err.Error(), "judgment miss") {
		t.Fatalf("submitNoVerdict(mistyped) = %v, want the judgment-miss error", err)
	}
	err = submitNoVerdict(toulmin.NewContext(), "k")
	if err == nil || !strings.Contains(err.Error(), "judgment miss") {
		t.Fatalf("submitNoVerdict(absent) = %v, want the judgment-miss error", err)
	}
}
