//ff:type feature=tangeul type=model
//ff:what GroundProvider — ground 이름(예 "source-body")을 실제 값으로 푸는 소비자 공급 함수. pkg/graph.GroundProvider와 동일 시그니처를 graph 미의존으로 재선언한다. gate.Context(제출 사실에서 URL/도메인 추출)와 요청당 스냅샷(lazy·캐시 resolve)을 받아 (값, 에러)를 낸다. 에러는 GateVerdict가 tier0 통과 후 terminal FAIL Fact로 환원한다.

package tangeul

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
)

// GroundProvider is the consumer-supplied function that resolves a ground name (e.g.
// "source-body") to its value. It redeclares pkg/graph.GroundProvider's signature
// without depending on graph. It receives the gate.Context (to extract the URL/domain
// from the submission facts) and the per-request ground.Snapshot (which resolves
// lazily and caches), and returns the resolved value or an error. GateVerdict reduces a
// non-nil error to a terminal FAIL Fact after tier-0 has passed.
type GroundProvider func(name string, gctx gate.Context, snap *ground.Snapshot) (string, error)
