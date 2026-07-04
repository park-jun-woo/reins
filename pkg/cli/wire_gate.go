//ff:func feature=cli type=helper control=sequence level=error
//ff:what wireGate — Options.Gate를 턴 런타임에 배선한다(명령 시작 시 1회 전량 검사). g가 nil이면 무동작(legacy 판정 유지). Src가 있으면 그걸, 없고 Path만 있으면 os.ReadFile로 gate.md 원문을 얻어 tangeul.Load로 전량 검사·조립한다(문서·registry 불일치는 여기서 즉시 명령 에러). rt에 gateDoc/gateCase("" ⇒ "제출 통과")/gateProvider와, Resolver를 ground.NewSnapshot으로 감싼 턴당 스냅샷 팩토리(newSnap)를 채운다.

package cli

import (
	"fmt"
	"os"

	"github.com/park-jun-woo/reins/pkg/ground"
	"github.com/park-jun-woo/reins/pkg/tangeul"
)

// wireGate binds Options.Gate onto the turn runtime (a once, whole-check at command
// start). A nil g is a no-op (the legacy judgment stays). It reads the gate.md source
// from g.Src, or from os.ReadFile(g.Path) when Src is nil, then tangeul.Load whole-checks
// and assembles it — a document/registry mismatch surfaces here as a command error. It
// fills rt.gateDoc/gateCase (default "제출 통과")/gateProvider and the per-turn snapshot
// factory (newSnap) wrapping g.Resolver via ground.NewSnapshot (Phase002 §7's supply).
func (rt *turnRuntime) wireGate(g *GateOptions) error {
	if g == nil {
		return nil
	}
	src := g.Src
	name := g.Path
	if src == nil && g.Path != "" {
		b, err := os.ReadFile(g.Path)
		if err != nil {
			return fmt.Errorf("gate: read %s: %w", g.Path, err)
		}
		src = b
	}
	if name == "" {
		name = "gate.md"
	}
	doc, err := tangeul.Load(src, name, g.Registry)
	if err != nil {
		return err
	}
	rt.gateDoc = doc
	rt.gateCase = g.Case
	if rt.gateCase == "" {
		rt.gateCase = "제출 통과"
	}
	rt.gateProvider = g.Provider
	resolver := g.Resolver
	rt.newSnap = func() *ground.Snapshot { return ground.NewSnapshot(resolver) }
	return nil
}
