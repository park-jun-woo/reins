//ff:func feature=cli type=helper control=sequence
//ff:what TestEscalateRootCauses — 루트커즈 ID 목록이 조회용 set(map[string]bool)으로 변환되는지 단언. 빈 목록은 빈 맵, 중복 ID는 하나로 합쳐지는 경계를 고정한다.

package cli

import "testing"

// TestEscalateRootCauses: the id list becomes a lookup set; empty input yields an
// empty map, and duplicates collapse into a single true entry.
func TestEscalateRootCauses(t *testing.T) {
	m := escalateRootCauses(nil)
	if len(m) != 0 {
		t.Fatalf("len = %d, want 0 for nil input", len(m))
	}

	m = escalateRootCauses([]string{"a", "b", "a"})
	if len(m) != 2 {
		t.Fatalf("len = %d, want 2", len(m))
	}
	if !m["a"] || !m["b"] {
		t.Fatalf("map = %v, want a and b true", m)
	}
	if m["c"] {
		t.Fatalf("map = %v, want c absent", m)
	}
}
