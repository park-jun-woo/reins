//ff:func feature=tangeul type=helper control=sequence
//ff:what TestDocEndpoint — endpoint 조회의 두 분기 고정: 존재하는 tangl:업무 이름은 (엔드포인트, true), 미지 이름은 (zero, false).

package tangeul

import "testing"

// TestDocEndpoint: a declared tangl:Provides name resolves to (endpoint, true);
// an unknown name yields (zero, false).
func TestDocEndpoint(t *testing.T) {
	d, _ := loadCoffee(t)

	ep, ok := d.endpoint("커피 만들기")
	if !ok || ep.Name != "커피 만들기" {
		t.Fatalf("endpoint = (%+v, %v), want the declared endpoint", ep, ok)
	}
	if len(ep.Runs) == 0 {
		t.Fatalf("endpoint %q has no run cases: %+v", ep.Name, ep)
	}

	ep, ok = d.endpoint("없는 업무")
	if ok || ep.Name != "" {
		t.Fatalf("unknown endpoint = (%+v, %v), want (zero, false)", ep, ok)
	}
}
