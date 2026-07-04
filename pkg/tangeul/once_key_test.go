//ff:func feature=tangeul type=helper control=sequence
//ff:what TestOnceKey — once 가드 키가 "once:주제.케이스.노드#인덱스" 형태로 결정적으로 조립되는지 검증한다.

package tangeul

import "testing"

// TestOnceKey: the once-guard key is deterministically assembled as
// "once:subject.case.node#index".
func TestOnceKey(t *testing.T) {
	got := onceKey("아메리카노", "컵 놓기 가능", "주문 접수", 0)
	want := "once:아메리카노.컵 놓기 가능.주문 접수#0"
	if got != want {
		t.Fatalf("onceKey = %q, want %q", got, want)
	}
	if a, b := onceKey("s", "c", "n", 1), onceKey("s", "c", "n", 2); a == b {
		t.Fatalf("distinct do indexes collided: %q", a)
	}
}
