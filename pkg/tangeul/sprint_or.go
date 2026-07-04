//ff:func feature=tangeul type=helper control=sequence
//ff:what sprintOr — toulmin.Fact 필드(any)를 결정론적 문자열로 환원한다: nil→"", 아니면 fmt.Sprint. factOf가 toulmin.Fact{Where/Expected/Actual}(any)를 quest.Fact(string)로 옮길 때 쓴다.

package tangeul

import "fmt"

// sprintOr reduces a toulmin.Fact field (typed any) to a deterministic string: nil
// becomes "", otherwise fmt.Sprint. factOf uses it to move a toulmin.Fact's
// Where/Expected/Actual (any) into a quest.Fact (string).
func sprintOr(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
