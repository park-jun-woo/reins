//ff:func feature=tangeul type=helper control=selection
//ff:what RegisterPred — 술어를 alias/name에 등록한다. 같은 alias.name 중복 등록은 에러(결정론적 매핑 보장). Pred.ID가 비면 "alias.name"으로 채운다.

package tangeul

import "fmt"

// RegisterPred registers predicate p under alias/name. A duplicate alias.name
// registration is an error (the mapping must stay deterministic). If p.ID is
// empty it is defaulted to "alias.name".
func (r *Registry) RegisterPred(alias, name string, p Pred) error {
	if r.preds[alias] == nil {
		r.preds[alias] = make(map[string]Pred)
	}
	if _, exists := r.preds[alias][name]; exists {
		return fmt.Errorf("tangeul: duplicate predicate registration: %s.%s", alias, name)
	}
	if p.ID == "" {
		p.ID = alias + "." + name
	}
	r.preds[alias][name] = p
	return nil
}
