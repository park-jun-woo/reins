//ff:func feature=tangeul type=helper control=selection
//ff:what levelName — toulmin.Level을 사람이 읽을 라벨로 바꾼다(Fail→"Fail", Review→"Review", 그 외→"Unset"). 공략집 렌더의 결정타 레벨 표기 전용 — 판정 로직 아님.

package tangeul

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// levelName maps a toulmin.Level to a human-readable label (Fail→"Fail",
// Review→"Review", otherwise "Unset"). It is only for the walkthrough's root-cause
// level text — not judgment logic.
func levelName(l toulmin.Level) string {
	switch l {
	case toulmin.Fail:
		return "Fail"
	case toulmin.Review:
		return "Review"
	default:
		return "Unset"
	}
}
