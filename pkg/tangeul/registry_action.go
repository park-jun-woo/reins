//ff:func feature=tangeul type=helper control=sequence
//ff:what action — alias/name으로 등록된 액션을 조회한다. 없으면 (nil, false).

package tangeul

// action looks up a registered action by alias/name.
func (r *Registry) action(alias, name string) (ActionFunc, bool) {
	fn, ok := r.acts[alias][name]
	return fn, ok
}
