//ff:func feature=cli type=helper control=sequence
//ff:what maxGenFailsOf — 루프 차단기 한도를 조달한다. opts.MaxGenFails>0이면 그 값, 아니면 defaultMaxGenFails(3). 생성 실패·판정 불발 연속 카운터가 이 한도에 이르면 loop를 에러로 중단한다. nil opts도 기본값으로 안전 처리.

package cli

// defaultMaxGenFails is the loop circuit-breaker fallback: this many consecutive
// generation failures / judgment misses on one item aborts the loop (item left TODO).
// Generation errors no longer consume a try (decision 2), so this breaker — not
// MaxTries — provides the termination guarantee for a persistent operational outage.
// LoopOptions.MaxGenFails overrides it; 0 falls back here.
const defaultMaxGenFails = 3

// maxGenFailsOf resolves the loop circuit-breaker limit: opts.MaxGenFails when positive,
// otherwise defaultMaxGenFails (3). The consecutive generation-failure / judgment-miss
// counter aborts the loop once it reaches this. A nil opts is handled safely as the default.
func maxGenFailsOf(opts *LoopOptions) int {
	if opts != nil && opts.MaxGenFails > 0 {
		return opts.MaxGenFails
	}
	return defaultMaxGenFails
}
