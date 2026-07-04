//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestGenerateErrorUnwrap — GenerateError.Unwrap이 원문 백엔드 에러를 그대로 노출해 errors.Is/As가 래퍼를 투과하는지 고정한다.

package cli

import (
	"errors"
	"testing"
)

// TestGenerateErrorUnwrap pins that GenerateError.Unwrap exposes the original backend
// error so errors.Is sees through the wrapper.
func TestGenerateErrorUnwrap(t *testing.T) {
	inner := errors.New("backend down")
	ge := &GenerateError{Err: inner}
	if ge.Unwrap() != inner {
		t.Fatalf("Unwrap() = %v, want the original inner error", ge.Unwrap())
	}
	if !errors.Is(ge, inner) {
		t.Fatal("errors.Is(ge, inner) = false, want true through Unwrap")
	}
}
