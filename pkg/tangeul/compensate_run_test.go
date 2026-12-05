//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestCompensateRun — 실행 실패 보상 2분기 고정: 보상 스택이 없으면(보상 성공) 원인 에러를 그대로 반환, 장전된 보상이 실패하면 tangl.ReviewError(Cause=원인, Compensate=보상 에러)로 승급.

package tangeul

import (
	"errors"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl"
)

// TestCompensateRun: with no armed stack (compensation succeeds as a no-op)
// the original error returns as-is; a failing armed compensation escalates to
// a tangl.ReviewError carrying both the cause and the compensation error.
func TestCompensateRun(t *testing.T) {
	cause := errors.New("원인")
	if got := compensateRun(toulmin.NewContext(), cause); got != cause {
		t.Fatalf("no stack: %v, want the original cause", got)
	}

	ctx := toulmin.NewContext()
	tangl.InitCompensation(ctx)
	comp := errors.New("보상 실패")
	tangl.PushCompensation(ctx, func() error { return comp })
	got := compensateRun(ctx, cause)
	var rev *tangl.ReviewError
	if !errors.As(got, &rev) {
		t.Fatalf("failed compensation: %v, want *tangl.ReviewError", got)
	}
	if rev.Cause != cause || rev.Compensate != comp {
		t.Fatalf("review = {Cause: %v, Compensate: %v}, want both preserved", rev.Cause, rev.Compensate)
	}
}
