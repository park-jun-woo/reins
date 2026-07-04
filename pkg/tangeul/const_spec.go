//ff:type feature=tangeul type=model
//ff:what ConstSpec — `tangl:정의` 상수를 술어에 운반하는 최소 Spec 구현. Name은 정의 용어(예: "최대 시도"), Value는 파싱된 리터럴(예: 3). 술어가 specs에서 ConstSpec을 찾아 기준값을 읽는다 — 문서의 정의 한 줄을 고치면 술어가 받는 기준이 바뀐다.

package tangeul

// ConstSpec carries a tangl:Definitions constant to a predicate as a toulmin
// Spec. Name is the definition term (e.g. "최대 시도"), Value is the parsed
// literal (e.g. 3). A predicate finds the ConstSpec in its specs and reads the
// threshold — editing the document's definition line changes what the predicate
// sees.
type ConstSpec struct {
	Name  string
	Value any
}
