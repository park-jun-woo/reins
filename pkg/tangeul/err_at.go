//ff:func feature=tangeul type=helper control=sequence
//ff:what errAt — path:line 접두 로드 에러를 만든다. 심볼 전량 검사가 미등록 심볼·미지원 구성을 소스 위치와 함께 보고할 때 쓴다(런타임 서프라이즈 금지).

package tangeul

import "fmt"

// errAt builds a load error prefixed with "path:line: ". resolveSymbols uses it
// to report an unregistered symbol or unsupported construct at its source
// location (no runtime surprise).
func errAt(path string, line int, format string, args ...any) error {
	return fmt.Errorf("%s:%d: %s", path, line, fmt.Sprintf(format, args...))
}
