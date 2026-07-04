//ff:func feature=quest type=helper control=sequence
//ff:what LockDone — DONE 잠금의 export(lockDone 액션용). 합성 FAIL verdict(RootCause "tries-exhausted", Reason "max tries exhausted")를 만들어 아이템을 DONE으로 잠근다 — 내부 lock이 Verdict를 요구하므로 방어선 회수의 감사 로그가 남는다. Log는 건드리지 않는다(방어적 잠금이라 Attempt를 세지 않는다).

package quest

// LockDone locks an item to DONE with a synthetic FAIL verdict (RootCause
// "tries-exhausted", Reason "max tries exhausted"). The internal lock requires a verdict,
// so this leaves an audit trail for the defensive reclaim of a Tries-exhausted-yet-TODO
// item. It does not touch the Log — a defensive lock counts no Attempt.
func LockDone(it *Item, now string) {
	v := Verdict{
		Outcome:   OutFail,
		RootCause: "tries-exhausted",
		Facts:     []Fact{{Where: "max tries exhausted"}},
	}
	lock(it, DONE, v, now)
}
