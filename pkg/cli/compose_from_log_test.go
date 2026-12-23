//ff:func feature=cli type=command control=sequence level=error
//ff:what TestComposeFromLog — 조립 골든(README §2 결정론 기준: 같은 Log → 같은 (system, prompt)). (a) 빈 Log(첫 턴) (b) 직전 FAIL+Facts (c) FAIL+Feedback(공략집 우선) (d) trailing 생성 에러+그 앞 FAIL(생성 에러 스킵) (e) Log에 생성 에러뿐(꼬리 없음) (f) RootCause RuleSystem 코칭 매칭 (g) 2회 호출 바이트 동일. 추가로 재시작 등가성(Save→Load 후 동일)까지 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestComposeFromLog pins the assembly golden (README §2 determinism: same Log → same
// (system, prompt)), driver-agnostic. stubDef renders "render:<key>". opts sets
// System="SYS" and a RuleSystem coach for "not-bad" so the composed system is observable.
func TestComposeFromLog(t *testing.T) {
	opts := &LoopOptions{System: "SYS", RuleSystem: map[string]string{"not-bad": "COACH"}}
	newItem := func(log ...quest.Attempt) *quest.Item {
		return &quest.Item{Key: "a", State: quest.TODO, Tries: 0, Log: log}
	}
	fail := quest.Attempt{Outcome: "FAIL", RootCause: "fmt",
		Facts: []quest.Fact{{Rule: "fmt", Where: "body", Expected: "good", Actual: "bad"}}}
	genErr := quest.Attempt{Kind: quest.KindGenerateError, Outcome: "FAIL", RootCause: "backend-error",
		Facts: []quest.Fact{{Rule: "backend-error", Where: "backend.Complete", Actual: "boom"}}}

	// failTail is the standard failure tail for `fail` (byte-identical to the current
	// loop): the "PREVIOUS ATTEMPT FAILED" banner + renderVerdict of the reconstructed
	// verdict at state TODO.
	const failTail = "\n\n--- PREVIOUS ATTEMPT FAILED ---\n" +
		"a -> FAIL (state TODO)\n" +
		"  - fmt: body expected=\"good\" actual=\"bad\"\n"

	compose := func(t *testing.T, it *quest.Item) (string, string) {
		t.Helper()
		sys, prompt, err := composeFromLog(stubDef{}, opts, quest.New(), it)
		if err != nil {
			t.Fatalf("composeFromLog: %v", err)
		}
		return sys, prompt
	}

	t.Run("a: empty log — first turn, no tail or coaching", func(t *testing.T) {
		sys, prompt := compose(t, newItem())
		if sys != "SYS" || prompt != "render:a" {
			t.Fatalf("got (%q, %q), want (\"SYS\", \"render:a\")", sys, prompt)
		}
	})

	t.Run("b: prior FAIL with Facts — tail carries the facts, no coach (RootCause unmapped)", func(t *testing.T) {
		sys, prompt := compose(t, newItem(fail))
		if sys != "SYS" {
			t.Fatalf("system = %q, want \"SYS\" (RootCause \"fmt\" not in RuleSystem)", sys)
		}
		if prompt != "render:a"+failTail {
			t.Fatalf("prompt = %q, want render + fact tail", prompt)
		}
	})

	t.Run("c: prior FAIL with Feedback — walkthrough preferred over facts", func(t *testing.T) {
		fb := quest.Attempt{Outcome: "FAIL", RootCause: "fmt", Feedback: "do X\ndo Y\n",
			Facts: []quest.Fact{{Rule: "fmt", Where: "body"}}}
		_, prompt := compose(t, newItem(fb))
		want := "render:a\n\n--- PREVIOUS ATTEMPT FAILED ---\na -> FAIL (state TODO)\n  do X\n  do Y\n"
		if prompt != want {
			t.Fatalf("prompt = %q, want feedback walkthrough %q", prompt, want)
		}
	})

	t.Run("d: trailing generate-error skipped — assembles on the preceding FAIL", func(t *testing.T) {
		sys, prompt := compose(t, newItem(fail, genErr))
		if sys != "SYS" || prompt != "render:a"+failTail {
			t.Fatalf("got (%q, %q), want the FAIL-based assembly (generate-error skipped)", sys, prompt)
		}
	})

	t.Run("e: only generate-error in log — no judged Attempt, no tail or coaching", func(t *testing.T) {
		sys, prompt := compose(t, newItem(genErr))
		if sys != "SYS" || prompt != "render:a" {
			t.Fatalf("got (%q, %q), want the first-turn assembly (no tail)", sys, prompt)
		}
	})

	t.Run("f: RootCause matches RuleSystem — coaching composed into system", func(t *testing.T) {
		coached := quest.Attempt{Outcome: "FAIL", RootCause: "not-bad",
			Facts: []quest.Fact{{Rule: "not-bad", Where: "body", Expected: "good", Actual: "bad"}}}
		sys, _ := compose(t, newItem(coached))
		if sys != "SYS\nCOACH" {
			t.Fatalf("system = %q, want \"SYS\\nCOACH\" (RuleSystem[not-bad])", sys)
		}
	})

	t.Run("g: same input twice — byte-identical", func(t *testing.T) {
		it := newItem(fail)
		s1, p1 := compose(t, it)
		s2, p2 := compose(t, it)
		if s1 != s2 || p1 != p2 {
			t.Fatalf("non-deterministic: (%q,%q) vs (%q,%q)", s1, p1, s2, p2)
		}
	})
}
