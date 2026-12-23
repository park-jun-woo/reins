//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what lastJudged — Log 뒤에서부터 trailing 생성 에러(Kind==KindGenerateError)를 건너뛴 마지막 판정 Attempt(Kind=="")를 돌려준다. 판정이 없으면 nil. 이것이 composeFromLog의 실패 꼬리·코칭 조립 기준으로, FAIL→생성 에러→재시도 시퀀스에서 직전 FAIL 피드백을 보존한다.

package cli

import "github.com/park-jun-woo/reins/pkg/quest"

// lastJudged returns the last judged Attempt (Kind=="") in the item's Log, scanning
// from the back and skipping trailing generation errors (Kind==KindGenerateError). It
// returns nil when no judged Attempt exists. This is composeFromLog's assembly anchor:
// a FAIL→generation-error→retry sequence keeps the prior FAIL's feedback because the
// generation error is skipped, never fed back as content critique.
func lastJudged(it *quest.Item) *quest.Attempt {
	for i := len(it.Log) - 1; i >= 0; i-- {
		if it.Log[i].Kind != quest.KindGenerateError {
			return &it.Log[i]
		}
	}
	return nil
}
