//ff:func feature=quest type=helper control=sequence
//ff:what TestLockPass — LockPass가 아이템을 PASS로 잠그고 verdict·reason·수집 시각을 스탬프하되 Log는 건드리지 않음을 고정한다(기록은 ApplyN 몫). 재호출이 같은 값으로 멱등임도 확인.

package quest

import "testing"

// TestLockPass: LockPass locks PASS and stamps verdict/reason/CollectedAt without touching
// the Log, and re-locking is idempotent.
func TestLockPass(t *testing.T) {
	it := &Item{Key: "x", State: TODO}
	v := Verdict{Outcome: OutPass}
	LockPass(it, v, "t1")
	if it.State != PASS || it.CollectedAt != "t1" || it.Verdict != string(OutPass) {
		t.Fatalf("state=%s collected=%s verdict=%s, want PASS/t1/PASS", it.State, it.CollectedAt, it.Verdict)
	}
	if len(it.Log) != 0 {
		t.Fatalf("Log has %d attempts, want 0 (LockPass does not record)", len(it.Log))
	}
	LockPass(it, v, "t1")
	if it.State != PASS || len(it.Log) != 0 {
		t.Fatalf("re-lock not idempotent: state=%s log=%d", it.State, len(it.Log))
	}
}
