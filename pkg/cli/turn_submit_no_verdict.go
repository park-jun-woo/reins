//ff:func feature=cli type=helper control=sequence level=error
//ff:what submitNoVerdict — runTurnSubmit이 CtxVerdict 부재 시 낼 명령 에러를 만든다. CtxGateErr(게이트 술어가 실은 Prepare 에러)가 있으면 그 error를 그대로 승격하고, 없으면 "판정 불발" 에러를 낸다 — §2의 (false, err evidence) 반환 규약의 소비 지점.

package cli

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/pkg/toulmin"
)

// submitNoVerdict builds the command error runTurnSubmit returns when CtxVerdict is absent.
// It promotes the CtxGateErr (the Prepare error the gate predicate stored) as-is when
// present, otherwise it returns a judgment-miss error — the consumption point of §2's
// (false, err evidence) return contract.
func submitNoVerdict(ctx toulmin.Context, key string) error {
	if v, ok := ctx.Get(ctxGateErr); ok {
		if err, ok := v.(error); ok {
			return err
		}
	}
	return fmt.Errorf("item %s: judgment miss — the gate produced no verdict", key)
}
