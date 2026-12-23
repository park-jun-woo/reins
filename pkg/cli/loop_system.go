//ff:func feature=cli type=helper control=sequence
//ff:what loopSystem — LoopOptions.System을 nil-safe로 읽는다. opts가 nil(loop 미옵트인 next 경로)이면 빈 문자열을 내 composeSystem이 기본 프롬프트로 폴백하게 한다.

package cli

// loopSystem reads LoopOptions.System nil-safely. When opts is nil (the next path of a
// consumer that never opts into loop), it returns "" so composeSystem falls back to the
// generic reins system prompt.
func loopSystem(opts *LoopOptions) string {
	if opts == nil {
		return ""
	}
	return opts.System
}
