//ff:type feature=tangeul type=model
//ff:what coffeeCounts — 커피 픽스처 액션별 발화 횟수 집계 구조체(once 가드 증명·틱 멱등성 계수용). loadCoffee가 채워 반환한다.

package tangeul

// coffeeCounts tallies each coffee action's invocation count (once-guard proof).
type coffeeCounts struct {
	placeCup, pourWater, extractShot, serve, coffeeStatus int
}
