//ff:func feature=quest type=helper control=sequence
//ff:what Attempt에서 quest.Verdict를 복원한다(조립·재렌더용 역변환). Outcome/Facts/Feedback/RootCause를 그대로 되싣어 Log 한 줄만으로 실패 꼬리가 바이트 동일하게 재생된다.

package quest

// Verdict reconstructs a quest.Verdict from a logged Attempt (the inverse of Apply's
// stamping). It carries Outcome/Facts/Feedback/RootCause back so a failure tail can be
// re-rendered byte-for-byte from the Log alone — the assembly-from-Log invariant.
func (a Attempt) Verdict() Verdict {
	return Verdict{
		Outcome:   Outcome(a.Outcome),
		Facts:     a.Facts,
		Feedback:  a.Feedback,
		RootCause: a.RootCause,
	}
}
