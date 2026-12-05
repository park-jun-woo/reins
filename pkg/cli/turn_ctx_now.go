//ff:func feature=cli type=helper control=sequence
//ff:what nowOf — ctx의 CtxNow(드라이버가 틱 시작 1회 주입한 UTC RFC3339)를 읽는다. 잠금·기록이 같은 시각을 써 멱등 재잠금이 바이트 동일해진다. 미주입 시(방어) 현재 UTC로 폴백.

package cli

import (
	"time"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// nowOf reads CtxNow (the UTC RFC3339 timestamp the driver injects once at tick start) so
// locking and recording share one instant, keeping an idempotent re-lock byte-identical.
// If unset (defensive) it falls back to the current UTC time.
func nowOf(ctx toulmin.Context) string {
	if v, ok := ctx.Get(ctxNow); ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return time.Now().UTC().Format(time.RFC3339)
}
