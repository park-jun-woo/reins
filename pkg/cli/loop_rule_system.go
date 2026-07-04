//ff:func feature=cli type=helper control=sequence
//ff:what loopRuleSystem — LoopOptions.RuleSystem을 nil-safe로 읽는다. opts가 nil이면 nil 맵을 내며, nil 맵 인덱싱은 빈 문자열이라 코칭이 붙지 않는다.

package cli

// loopRuleSystem reads LoopOptions.RuleSystem nil-safely. When opts is nil it returns a
// nil map; indexing a nil map yields "", so no rule coaching is appended.
func loopRuleSystem(opts *LoopOptions) map[string]string {
	if opts == nil {
		return nil
	}
	return opts.RuleSystem
}
