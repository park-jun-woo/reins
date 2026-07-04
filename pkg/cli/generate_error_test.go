//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestGenerateErrorError — GenerateError.Error가 원문 백엔드 에러 메시지를 "generate: " 접두로 감싸 렌더하는지 고정한다.

package cli

import (
	"errors"
	"testing"
)

// TestGenerateErrorError pins that GenerateError.Error renders the wrapped backend
// error message behind the "generate: " prefix.
func TestGenerateErrorError(t *testing.T) {
	ge := &GenerateError{Err: errors.New("boom")}
	if got := ge.Error(); got != "generate: boom" {
		t.Fatalf("Error() = %q, want %q", got, "generate: boom")
	}
}
