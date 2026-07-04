//ff:func feature=tangeul type=helper control=selection
//ff:what RegisterAction — 액션을 alias/name에 등록한다. 같은 alias.name 중복 등록은 에러. 술어와 별도 네임스페이스라 같은 alias.name이 술어·액션 양쪽에 있을 수는 있다(단, 문서의 참조 자리가 각각을 강제).

package tangeul

import "fmt"

// RegisterAction registers action fn under alias/name. A duplicate alias.name
// registration is an error. Actions live in a namespace separate from
// predicates, so the same alias.name may exist as both — the document's
// reference slot (using vs do/undo) decides which is looked up.
func (r *Registry) RegisterAction(alias, name string, fn ActionFunc) error {
	if r.acts[alias] == nil {
		r.acts[alias] = make(map[string]ActionFunc)
	}
	if _, exists := r.acts[alias][name]; exists {
		return fmt.Errorf("tangeul: duplicate action registration: %s.%s", alias, name)
	}
	r.acts[alias][name] = fn
	return nil
}
