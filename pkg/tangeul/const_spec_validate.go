//ff:func feature=tangeul type=helper control=sequence
//ff:what Validate — ConstSpec는 항상 유효(toulmin Spec 인터페이스 요구).

package tangeul

// Validate always succeeds — a ConstSpec carries a definition value verbatim.
func (s ConstSpec) Validate() error { return nil }
