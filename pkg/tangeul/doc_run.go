//ff:func feature=tangeul type=helper control=sequence
//ff:what Doc.Run — gen/render_endpoint_run.go의 런타임 대응. tangl:업무 엔드포인트를 실행한다: Required(필수 필드) → InitCompensation → 각 케이스 Run(문서 순서) → 에러 시 Compensate(보상 실패는 tangl.Review로 승급) 후 반환 → 전부 성공 시 CommitCompensation. 케이스 수준 필수다는 정보용(no-op), 엔드포인트 필수다만 검사한다.

package tangeul

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"github.com/park-jun-woo/toulmin/pkg/tangl"
)

// Run executes a tangl:Provides endpoint (the runtime counterpart of
// gen/render_endpoint_run.go): Required guards its fields, InitCompensation arms
// a fresh stack, each case is Run in document order, the first handler error
// triggers LIFO Compensate (escalating to tangl.Review on a failed compensation)
// and returns, and CommitCompensation discards the stack on success. Case-level
// requires are informational (no-op) here; only the endpoint's requires are
// checked.
func (d *Doc) Run(endpoint string, ctx toulmin.Context) error {
	ep, ok := d.endpoint(endpoint)
	if !ok {
		return fmt.Errorf("tangeul: unknown endpoint %q", endpoint)
	}
	fields := make([]string, len(ep.Requires))
	for i, r := range ep.Requires {
		fields[i] = r.Field
	}
	if err := tangl.Required(ctx, fields...); err != nil {
		return err
	}
	tangl.InitCompensation(ctx)
	for _, name := range ep.Runs {
		if _, _, err := d.cases[name].g.Run(ctx); err != nil {
			return compensateRun(ctx, err)
		}
	}
	tangl.CommitCompensation(ctx)
	return nil
}
