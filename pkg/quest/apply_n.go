//ff:func feature=quest type=helper control=selection
//ff:what ApplyN은 기존 시도 한도 API를 유지하고 ApplyDecision은 전달받은 마지막 시도 판정을 기록한다.

package quest

// ApplyN preserves the threshold-based API for direct callers.
func ApplyN(it *Item, v Verdict, now string, maxTries int) {
	ApplyDecision(it, v, now, it.Tries+1 >= maxTries)
}

// ApplyDecision records a verdict using the caller's final-attempt decision.
// Only a failed submission consumes a try.
func ApplyDecision(it *Item, v Verdict, now string, final bool) {
	it.Log = append(it.Log, Attempt{
		Try: it.Tries + 1, Outcome: string(v.Outcome), Reason: v.Reason(),
		RootCause: v.RootCause, Facts: v.Facts, Feedback: v.Feedback,
	})
	switch v.Outcome {
	case OutPass:
		lock(it, PASS, v, now)
	case OutReview:
		lock(it, REVIEW, v, now)
	case OutSkip:
		lock(it, SKIPPED, v, now)
	case OutBlock:
		lock(it, BLOCKED, v, now)
	default: // OutFail
		it.Tries++
		if final {
			lock(it, DONE, v, now)
		}
	}
}
