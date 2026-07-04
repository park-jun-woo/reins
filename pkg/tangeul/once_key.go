//ff:func feature=tangeul type=helper control=sequence
//ff:what onceKey — gen/once_key.go와 동일한 once 가드 키 규약: "once:<subject>.<case>.<node>#<n>" (노드의 n번째(0-based) do). 코드젠과 같은 키를 써야 같은 ctx에서 틱 멱등성이 일치한다.

package tangeul

import "fmt"

// onceKey builds the once-guard key convention identical to gen/once_key.go:
// "once:<subject>.<case>.<node>#<n>" for the n-th (0-based) do on the node. Using
// the same key as codegen keeps tick idempotency identical under the same ctx.
func onceKey(subject, caseName, nodeName string, n int) string {
	return fmt.Sprintf("once:%s.%s.%s#%d", subject, caseName, nodeName, n)
}
