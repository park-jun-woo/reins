//ff:func feature=tangeul type=helper control=sequence
//ff:what TestParseConstLiteral — 정의 리터럴 파싱 4분기 고정: 빈 문자열→nil, 정수→int, 소수→float64, 그 외(단위 접미)→원문 string.

package tangeul

import "testing"

// TestParseConstLiteral: empty → nil, integer → int, decimal → float64,
// anything else (unit-suffixed) → the verbatim string.
func TestParseConstLiteral(t *testing.T) {
	if got := parseConstLiteral(""); got != nil {
		t.Fatalf("empty = %v, want nil", got)
	}
	if got := parseConstLiteral("650"); got != 650 {
		t.Fatalf("650 = %v (%T), want int 650", got, got)
	}
	if got := parseConstLiteral("6.5"); got != 6.5 {
		t.Fatalf("6.5 = %v (%T), want float64 6.5", got, got)
	}
	if got := parseConstLiteral("65°C"); got != "65°C" {
		t.Fatalf("65°C = %v (%T), want verbatim string", got, got)
	}
}
