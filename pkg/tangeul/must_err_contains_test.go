//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what mustErrContains — 에러가 존재하고 지정 부분 문자열을 포함하는지 단언하는 테스트 헬퍼. nil이거나 불포함이면 즉시 실패.

package tangeul

import (
	"strings"
	"testing"
)

// mustErrContains asserts err is non-nil and contains the wanted substring.
func mustErrContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not contain %q", err.Error(), want)
	}
}
