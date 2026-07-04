//ff:type feature=tangeul type=model
//ff:what supersededEvent — 평가 중 흡수된 곁가지 1건의 기록. absorbed는 배제되어 집계에서 빠진 활성 위반 노드의 규칙 ID, by는 그를 흡수한 활성 상류 노드의 규칙 ID. 공략집 렌더의 "X에 의해 superseded → 곁가지" 한 줄 입력(pkg/graph의 supersessionEvent 대응).

package tangeul

// supersededEvent records one side-branch absorbed during evaluation: absorbed is the
// rule ID of the active violation node that was superseded (dropped from the tally),
// by is the rule ID of the active upstream node that absorbed it. It feeds the
// walkthrough's "superseded by X → side-branch" line (the counterpart of pkg/graph's
// supersessionEvent).
type supersededEvent struct {
	absorbed string
	by       string
}
