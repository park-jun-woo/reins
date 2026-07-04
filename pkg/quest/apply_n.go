//ff:func feature=quest type=helper control=selection
//ff:what ApplyN — maxTries를 인자화한 Apply. verdict를 래칫에 적용한다: PASS/REVIEW/SKIPPED/BLOCKED는 잠금, FAIL은 Tries++(maxTries에 이르면 DONE 잠금). now 주입(순수). Apply는 ApplyN(…, MaxTries) 위임이라 기준값의 SSOT가 호출자(Phase004는 문서 정의 `최대 시도`)로 올라간다 — 같은 (Item, Verdict, now, maxTries)면 Apply와 바이트 동일한 Item.

package quest

// ApplyN transitions an item per a gate Verdict with an injected maxTries threshold.
// It is the maxTries-parameterized core of Apply (which delegates ApplyN(…, MaxTries)):
// PASS/REVIEW/SKIPPED/BLOCKED lock the item and stamp CollectedAt; FAIL is a failed
// attempt (Tries++, locking to DONE once Tries reaches maxTries). Every call appends an
// Attempt. Lifting the threshold to a parameter moves its single source of truth to the
// caller — Phase004 reads the document's `최대 시도` definition — while keeping the
// resulting Item byte-identical to Apply for the same (Item, Verdict, now, maxTries).
func ApplyN(it *Item, v Verdict, now string, maxTries int) {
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
		if it.Tries >= maxTries {
			lock(it, DONE, v, now)
		}
	}
}
