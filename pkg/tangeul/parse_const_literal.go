//ff:func feature=tangeul type=helper control=sequence
//ff:what parseConstLiteral — 정의 리터럴 문자열을 파싱된 any로 바꾼다. 정수면 int, 소수면 float64, 그 외(단위 접미 "65°C" 등)는 원문 string. gen/is_numeric_literal.go의 판정과 정합.

package tangeul

import "strconv"

// parseConstLiteral turns a definition literal string into a parsed any: an
// integer becomes int, a decimal becomes float64, anything else (a unit-suffixed
// literal like "65°C") stays the verbatim string. This aligns with
// gen/is_numeric_literal.go's numeric test.
func parseConstLiteral(s string) any {
	if s == "" {
		return nil
	}
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}
