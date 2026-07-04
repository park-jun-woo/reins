//ff:func feature=quest type=helper control=sequence
//ff:what verdict를 래칫에 적용한다(ApplyN(…, MaxTries) 위임). PASS/REVIEW/SKIPPED/BLOCKED는 잠금, FAIL은 Tries++(MaxTries면 DONE 잠금). now 주입(순수). 기준값 MaxTries 상수는 이 얇은 어댑터가 고정하고, 문서 구동(Phase004)은 ApplyN을 직접 호출해 문서 정의를 기준으로 쓴다.

package quest

// Apply transitions an item per a gate Verdict, delegating to ApplyN with the package
// MaxTries constant. It is a pure state mutation (now is injected). PASS/REVIEW/SKIPPED/
// BLOCKED lock the item and stamp CollectedAt; FAIL is a failed attempt (Tries++, locking
// to DONE once Tries reaches MaxTries). This thin adapter pins the constant threshold; the
// document-driven turn runtime (Phase004) calls ApplyN directly to use the `최대 시도`
// definition as the threshold instead.
func Apply(it *Item, v Verdict, now string) {
	ApplyN(it, v, now, MaxTries)
}
