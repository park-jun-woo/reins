//ff:func feature=tangeul type=helper control=sequence
//ff:what TestFactOf — Evidence→Fact 이관 고정: toulmin.Fact 관례 타입이면 Where/Expected/Actual을 문자열화(nil→"")하고, 아니면 zero 필드. Rule에는 노드명이 아니라 바인딩 Pred.ID가 찍힌다.

package tangeul

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// TestFactOf: a toulmin.Fact evidence maps Where/Expected/Actual to strings
// (nil → ""), a non-Fact evidence leaves them empty; Rule always carries the
// binding's rule ID.
func TestFactOf(t *testing.T) {
	got := factOf(remainingEntry{
		bind:  NodeBind{ID: "r1", Name: "노드"},
		entry: toulmin.TraceEntry{Evidence: toulmin.Fact{Where: "w", Expected: 3, Actual: nil}},
	})
	want := quest.Fact{Rule: "r1", Where: "w", Expected: "3", Actual: ""}
	if got != want {
		t.Fatalf("factOf(fact evidence) = %+v, want %+v", got, want)
	}
	got2 := factOf(remainingEntry{bind: NodeBind{ID: "r2"}, entry: toulmin.TraceEntry{Evidence: "not-a-fact"}})
	if (got2 != quest.Fact{Rule: "r2"}) {
		t.Fatalf("factOf(non-fact evidence) = %+v, want zero fields with Rule r2", got2)
	}
}
