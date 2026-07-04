//ff:func feature=tangeul type=helper control=selection
//ff:what Validate — 빈 노드 이름을 거부한다(toulmin Spec 인터페이스 요구).

package tangeul

import "errors"

// Validate rejects an empty node name.
func (s nodeSpec) Validate() error {
	if s.Node == "" {
		return errors.New("tangeul: node name must not be empty")
	}
	return nil
}
