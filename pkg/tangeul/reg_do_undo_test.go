//ff:func feature=tangeul type=helper control=sequence
//ff:what regDoUndo — 팔.do / 팔.undo 액션 한 쌍을 등록한 registry를 만드는 테스트 헬퍼(TestNodeRunHandler에서 추출).

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// regDoUndo builds a registry carrying one 팔.do / 팔.undo action pair
// (extracted from TestNodeRunHandler).
func regDoUndo(t *testing.T, do func(toulmin.Context) error, undo func(toulmin.Context) error) *Registry {
	t.Helper()
	reg := NewRegistry()
	if err := reg.RegisterAction("팔", "do", do); err != nil {
		t.Fatal(err)
	}
	if err := reg.RegisterAction("팔", "undo", undo); err != nil {
		t.Fatal(err)
	}
	return reg
}
