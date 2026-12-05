//ff:func feature=cli type=helper control=sequence
//ff:what TestAutoOf — 실행 모드 조회의 전 분기 고정: ctxAuto 부재→false(수동), bool true→true, bool false→false, 타입 불일치→false.

package cli

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestAutoOf pins every branch of autoOf: an absent ctxAuto reads as manual (false),
// a bool is returned as-is, and a mistyped value reads as manual (false).
func TestAutoOf(t *testing.T) {
	if autoOf(toulmin.NewContext()) {
		t.Fatal("autoOf(absent) = true, want false")
	}
	on := toulmin.NewContext()
	on.Set(ctxAuto, true)
	if !autoOf(on) {
		t.Fatal("autoOf(true) = false, want true")
	}
	off := toulmin.NewContext()
	off.Set(ctxAuto, false)
	if autoOf(off) {
		t.Fatal("autoOf(false) = true, want false")
	}
	bad := toulmin.NewContext()
	bad.Set(ctxAuto, "yes")
	if autoOf(bad) {
		t.Fatal("autoOf(mistyped) = true, want false")
	}
}
