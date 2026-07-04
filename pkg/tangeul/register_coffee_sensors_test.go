//ff:func feature=tangeul type=helper control=iteration dimension=1
//ff:what registerCoffeeSensors — 커피 픽스처 센서 술어 6종을 registry에 등록하는 테스트 헬퍼. 각 술어는 매핑된 ctx bool 키를 읽는다(loadCoffee에서 추출).

package tangeul

import "testing"

// registerCoffeeSensors registers the coffee fixture's sensor predicates; each
// one reads its mapped ctx bool key (extracted from loadCoffee).
func registerCoffeeSensors(t *testing.T, reg *Registry) {
	t.Helper()
	sensors := map[string]string{
		"isOrdered":      "ordered",
		"noCupAvailable": "noCup",
		"cupIsPlaced":    "cupPlaced",
		"waterIsPoured":  "waterPoured",
		"isComplete":     "complete",
		"temperatureLow": "tempLow",
	}
	for name, key := range sensors {
		if err := reg.RegisterPred("센서", name, boolPred(key)); err != nil {
			t.Fatal(err)
		}
	}
}
