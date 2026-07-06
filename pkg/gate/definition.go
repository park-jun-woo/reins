//ff:type feature=gate type=model
//ff:what 퀘스트 도메인 계약(4메서드). Seed(입력→초기 TODO), Render(세션+아이템→작성 프롬프트+검증 컨텍스트; read-only), Prepare(세션+아이템+제출+실행모드(auto)→Context; short≠nil이면 게이트 단락; s.Meta 읽기·갱신 가능), Rules(위반-규칙 카탈로그). auto는 이 판정을 구동한 실행 모드(true=내부 틱/loop 자동, false=수동 next/submit) — 턴 ctx의 ctxAuto에서 파생하며 세션에 영속되지 않는다(compose는 Log-단독). 이 인터페이스만 구현하면 reins가 래칫·명령·집계·export를 공급한다.

package gate

import "github.com/park-jun-woo/reins/pkg/quest"

// Definition is the per-quest domain contract. Implement these four and reins
// supplies the ratchet, command skeleton, aggregation, and export.
type Definition interface {
	// Seed creates the initial TODO items from CLI args (files, dirs, a stream).
	Seed(args []string) ([]*quest.Item, error)
	// Render returns the authoring prompt + verification context — the writing prompt
	// and verification context ONLY. The standard failure tail (the previous FAIL's
	// feedback) is owned by reins's turn assembly (composeFromLog), not by Render: a
	// Definition that reconstructs its own tail double-exposes it on the next/loop
	// prompt (see Phase005 Breaking Change). It receives the loaded session so it can
	// read run-scoped state from s.Meta (e.g. a WARC cache dir) when building the
	// prompt. Render is read-only: `next` does not Save, so Render must never mutate
	// s.Meta.
	Render(s *quest.Session, it *quest.Item) (string, error)
	// Prepare decodes a raw submission into an evaluation Context. A non-nil short
	// verdict short-circuits the gate (e.g. SKIPPED when the source is untrusted).
	// It receives the loaded session so it can read AND update s.Meta (e.g. a
	// per-host robots cache); `submit` Saves after Prepare, so those Meta writes
	// persist. auto is the run mode that drove this judgment — true when the
	// internal tick driver (the `loop` command) generated the submission, false for
	// a manual next/submit. It is derived from the turn ctx's ctxAuto and is NOT
	// session state (compose stays Log-only); a Definition whose Prepare-time side
	// effects differ between generated and manually authored submissions (e.g.
	// writing a generated artifact to disk only under loop) branches on it. The old
	// quest.MetaLoop seam is replaced by this explicit argument.
	Prepare(s *quest.Session, it *quest.Item, raw []byte, auto bool) (ctx Context, short *quest.Verdict, err error)
	// Rules is the gate's violation-rule catalog.
	Rules() []Rule
}
