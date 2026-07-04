//ff:func feature=tangeul type=helper control=sequence
//ff:what SpecName — 정의 용어 이름을 반환한다(toulmin Spec 인터페이스 요구).

package tangeul

// SpecName returns the definition term name (toulmin Spec interface).
func (s ConstSpec) SpecName() string { return s.Name }
