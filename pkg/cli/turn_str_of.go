//ff:func feature=cli type=helper control=sequence
//ff:what strOf — ctx의 문자열 값을 키로 꺼낸다. 부재·타입 불일치는 ("", false). CtxSystem/CtxPrompt/CtxSubmission 조회를 공유한다.

package cli

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// strOf reads a string ctx value by key, or ("", false) when absent or mistyped. It is the
// shared lookup for CtxSystem/CtxPrompt/CtxSubmission.
func strOf(ctx toulmin.Context, key string) (string, bool) {
	v, ok := ctx.Get(key)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}
