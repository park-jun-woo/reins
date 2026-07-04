//ff:func feature=cli type=helper control=sequence
//ff:what fakeDef.Rules — 빈 규칙 카탈로그(fakeDef는 Prepare의 short로만 판정을 몰아 규칙 집계를 우회한다).

package cli

import "github.com/park-jun-woo/reins/pkg/gate"

func (d fakeDef) Rules() []gate.Rule { return nil }
