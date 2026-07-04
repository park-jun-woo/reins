//ff:func feature=tangeul type=helper control=sequence
//ff:what pred — alias/name으로 등록된 술어를 조회한다. 없으면 (zero, false).

package tangeul

// pred looks up a registered predicate by alias/name.
func (r *Registry) pred(alias, name string) (Pred, bool) {
	p, ok := r.preds[alias][name]
	return p, ok
}
