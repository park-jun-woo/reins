//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what resolveGrounds — tier1이 선언한 ground 이름들을 provider로 1회씩 lazy resolve해 map으로 채운다(스냅샷 캐시로 같은 ground 재읽기는 provider 0회 추가). 이름이 없으면 provider 호출 0회(네트워크 0). resolve 에러는 즉시 terminal FAIL Verdict(Rule:"ground", Where:<이름>, Actual:<err>)로 반환하고 그 자리에서 멈춘다. 성공 시 grounds 맵과 nil Verdict 포인터. pkg/graph.resolveGrounds 대응.

package tangeul

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/quest"
)

// resolveGrounds resolves each ground name declared by tier-1 nodes once via the
// provider and fills the returned map (the snapshot caches, so a repeat read of the
// same ground adds zero provider calls). With no names it makes zero provider calls
// (zero network). A resolve error is returned immediately as a terminal FAIL Verdict
// (Rule:"ground", Where:<name>, Actual:<err>), stopping at that name. On success it
// returns the grounds map and a nil Verdict pointer. The counterpart of
// pkg/graph.resolveGrounds.
func resolveGrounds(rt *caseRT, gctx gate.Context, snap *ground.Snapshot, provider GroundProvider) (map[string]string, *quest.Verdict) {
	names := tier1GroundNames(rt)
	if len(names) == 0 {
		return nil, nil
	}
	grounds := make(map[string]string, len(names))
	for _, name := range names {
		val, err := provider(name, gctx, snap)
		if err != nil {
			v := quest.Verdict{
				Outcome: quest.OutFail,
				Facts: []quest.Fact{{
					Rule:   "ground",
					Where:  name,
					Actual: err.Error(),
				}},
			}
			return nil, &v
		}
		grounds[name] = val
	}
	return grounds, nil
}
