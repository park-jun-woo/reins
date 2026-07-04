//ff:func feature=quest type=helper control=sequence
//ff:what LockPass — PASS 잠금의 export(내부 lock의 PASS 특화 래퍼). 아이템을 PASS로 잠그고 verdict·reason·수집 시각(now)을 스탬프한다. Log는 건드리지 않는다 — 기록(Attempt 적재)은 ApplyN이 맡는다. lockPass 액션과 recordAttempt(ApplyN)의 PASS 분기가 같은 now·verdict를 공유하므로 순서와 무관하게 멱등(재잠금이 같은 값).

package quest

// LockPass locks an item to PASS, stamping the verdict, reason, and collection time
// (now). It is the exported, PASS-specialized wrapper over the internal lock and does
// not touch the Log — appending the Attempt is ApplyN's job. Because the lockPass action
// and recordAttempt's (ApplyN) PASS branch share the same now and verdict, running both
// in either order is idempotent: the second lock rewrites identical values.
func LockPass(it *Item, v Verdict, now string) {
	lock(it, PASS, v, now)
}
