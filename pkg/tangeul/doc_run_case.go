//ff:func feature=tangeul type=helper control=sequence
//ff:what Doc.RunCase — 케이스 하나를 Run 모드로 실행한다(내부 틱 드라이버용). 케이스 그래프의 toulmin Run을 얇게 감싼다 — do/once 발화와 run 캐스케이드를 돌린다. 보상 래핑은 Doc.Run(엔드포인트)이 소유하고, 틱 보상 규약은 Phase004 드라이버가 소유한다.

package tangeul

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// RunCase runs a single case in Run mode (for the internal tick driver): a thin
// wrapper over the case graph's toulmin Run, which fires do/once actions and the
// run cascade. Compensation wrapping is owned by Doc.Run (endpoint); tick
// compensation semantics are owned by the Phase004 driver.
func (d *Doc) RunCase(name string, ctx toulmin.Context) error {
	rt, ok := d.cases[name]
	if !ok {
		return fmt.Errorf("tangeul: unknown case %q", name)
	}
	_, _, err := rt.g.Run(ctx)
	return err
}
