//ff:func feature=quest type=helper control=sequence
//ff:what TestLockDone — LockDone이 아이템을 DONE으로 잠그고 합성 FAIL verdict(Reason "max tries exhausted")를 스탬프하되 Log는 건드리지 않음(방어적 잠금이라 Attempt를 세지 않음)을 고정한다.

package quest

import "testing"

// TestLockDone: LockDone locks DONE with a synthetic FAIL verdict (Reason "max tries
// exhausted") and does not touch the Log (a defensive lock counts no Attempt).
func TestLockDone(t *testing.T) {
	it := &Item{Key: "x", State: TODO, Tries: 3}
	LockDone(it, "t9")
	if it.State != DONE || it.CollectedAt != "t9" {
		t.Fatalf("state=%s collected=%s, want DONE/t9", it.State, it.CollectedAt)
	}
	if it.Verdict != string(OutFail) || it.Reason != "max tries exhausted" {
		t.Fatalf("verdict=%s reason=%q, want FAIL/'max tries exhausted'", it.Verdict, it.Reason)
	}
	if len(it.Log) != 0 {
		t.Fatalf("Log has %d attempts, want 0 (defensive lock records nothing)", len(it.Log))
	}
}
