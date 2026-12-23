//ff:type feature=gate type=model
//ff:what 퀘스트 소비자가 제공하는 측정과 프롬프트 계약.

package gate

import "github.com/park-jun-woo/tomun/pkg/quest"

// Definition is the per-quest domain contract. Implement these four and tomun
// supplies the ratchet, command skeleton, aggregation, and export.
type Definition interface {
	// Seed creates the initial TODO items from CLI args (files, dirs, a stream).
	Seed(args []string) ([]*quest.Item, error)
	// Render returns the authoring prompt + verification context — the writing prompt
	// and verification context ONLY. The standard failure tail (the previous FAIL's
	// feedback) is owned by tomun's turn assembly (composeFromLog), not by Render: a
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
	// a manual next/submit. It is per invocation and is not
	// session state (compose stays Log-only); a Definition whose Prepare-time side
	// effects differ between generated and manually authored submissions (e.g.
	// writing a generated artifact to disk only under loop) branches on it. The old
	// quest.MetaLoop seam is replaced by this explicit argument.
	Prepare(s *quest.Session, it *quest.Item, raw []byte, auto bool) (ctx Context, short *quest.Verdict, err error)
	// Rules is the gate's violation-rule catalog.
	Rules() []Rule
}
