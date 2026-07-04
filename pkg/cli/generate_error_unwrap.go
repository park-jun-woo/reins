//ff:func feature=cli type=helper control=sequence
//ff:what GenerateError.Unwrap — 래핑한 원문 백엔드 에러를 노출한다(errors.As/Is 지원). 틱 드라이버가 errors.As로 *GenerateError를 잡고 backendErrorVerdict에 원문을 넘긴다.

package cli

// Unwrap returns the original backend error so errors.As/Is see through the GenerateError
// wrapper.
func (e *GenerateError) Unwrap() error { return e.Err }
