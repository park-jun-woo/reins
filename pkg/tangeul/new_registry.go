//ff:func feature=tangeul type=helper control=sequence
//ff:what NewRegistry — 빈 Registry를 생성한다. 술어 맵과 액션 맵을 초기화한다. RegisterPred/RegisterAction으로 심볼을 채운다.

package tangeul

// NewRegistry creates an empty Registry with initialized predicate and action
// namespaces. Populate it with RegisterPred and RegisterAction.
func NewRegistry() *Registry {
	return &Registry{
		preds: make(map[string]map[string]Pred),
		acts:  make(map[string]map[string]ActionFunc),
	}
}
