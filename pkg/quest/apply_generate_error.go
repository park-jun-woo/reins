//ff:func feature=quest type=helper control=sequence
//ff:what 생성 에러 Attempt를 래칫에 기록한다(결정 2). Kind=KindGenerateError 스탬프 + Tries 불변 + 잠금 없음 — 아이템은 TODO로 남는다. Try는 진행 중 try 번호(it.Tries+1)를 그대로 써 같은 try 안의 불발로 읽힌다. now는 Phase004 인계용 시그니처 정합(생성 에러는 CollectedAt를 찍지 않음).

package quest

// ApplyGenerateError records a generation-error Attempt (decision 2): it stamps
// Kind=KindGenerateError, leaves Tries unchanged, and takes no lock, so the item stays
// TODO. Try reuses the in-progress try number (it.Tries+1) — the record reads as a
// non-attempt within the same try, and a later judged Attempt may share that Try number
// (Try is a coordinate, not a sequence). Unlike Apply this is not a try-counting event:
// termination for persistent generation failure is the loop circuit breaker's job, not
// MaxTries. now is kept for signature parity with Apply (Phase004 handoff); a generation
// error stamps no CollectedAt.
func ApplyGenerateError(it *Item, v Verdict, now string) {
	it.Log = append(it.Log, Attempt{
		Try: it.Tries + 1, Kind: KindGenerateError, Outcome: string(v.Outcome),
		Reason: v.Reason(), RootCause: v.RootCause, Facts: v.Facts, Feedback: v.Feedback,
	})
}
