package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestWorkflowTurns(t *testing.T) {
	dir := t.TempDir()
	s := quest.New()
	s.Items = []*quest.Item{{Key: "one", State: quest.TODO}, {Key: "two", State: quest.TODO}}
	w := &workflow{turnRuntime: &turnRuntime{s: s, sessionPath: dir + "/session.json", outPath: dir + "/results.jsonl"}}
	noop := func(any) error { return nil }
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := w.turns(0)(ctx, noop); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
	if err := w.turns(0)(t.Context(), noop); err == nil {
		t.Fatal("unrecorded turn repeated")
	}
	n := 0
	err := w.turns(1)(t.Context(), func(v any) error {
		n++
		a := v.(*attempt)
		if a.item != s.Items[0] || a.approved || a.verdict != nil || a.recorded || n > 2 {
			t.Fatalf("unexpected attempt %d: %+v", n, a)
		}
		c := toulmin.NewContext()
		b := toulmin.Backing{toulmin.InSpec{Name: "turn", Value: a}}
		pass := append(b, toulmin.InSpec{Name: "verdict", Value: quest.Verdict{Outcome: quest.OutPass}})
		if err := Resolve(c, pass); err == nil {
			t.Fatal("PASS accepted without gate approval")
		}
		if n == 1 {
			fail := append(b, toulmin.InSpec{Name: "verdict", Value: quest.Verdict{Outcome: quest.OutFail}})
			if err := Resolve(c, fail); err != nil {
				return err
			}
		} else {
			if err := Approve(c, b); err != nil {
				return err
			}
			if err := Resolve(c, pass); err != nil {
				return err
			}
		}
		if err := Record(c, b); err != nil {
			return err
		}
		if err := Record(c, b); err == nil {
			t.Fatal("recorded a turn twice")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := quest.Load(w.sessionPath)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 || w.processed != 1 || saved.Items[0].State != quest.PASS || !saved.Items[0].Emitted || saved.Items[1].State != quest.TODO {
		t.Fatalf("unexpected session: %+v", saved.Items)
	}
}

func TestPolicyAttempts(t *testing.T) {
	dir := t.TempDir()
	s := quest.New()
	it := &quest.Item{Key: "one", State: quest.TODO}
	s.Items = []*quest.Item{it}
	w := &workflow{turnRuntime: &turnRuntime{s: s, sessionPath: dir + "/session.json", outPath: dir + "/results.jsonl"}}
	ctx := toulmin.NewContext()
	input := func(a *attempt, final bool) toulmin.Backing {
		ctx.Set("turn", a)
		return toulmin.Backing{toulmin.InSpec{Name: "turn", Value: map[string]any{"attempt": toulmin.CtxRef{Path: []string{"turn"}}, "final": final}}}
	}
	for i := 1; i <= 2; i++ {
		a := newAttempt(w, it)
		a.generationErr = errors.New("offline")
		if a.FailureNumber != i {
			t.Fatal(a.FailureNumber)
		}
		err := RecordOutage(ctx, input(a, i == 2))
		if (i == 1 && err != nil) || (i == 2 && !errors.Is(err, a.generationErr)) || it.Tries != 0 || it.State != quest.TODO {
			t.Fatalf("outage %d: %v %+v", i, err, it)
		}
	}
	for i := 1; i <= 2; i++ {
		a := newAttempt(w, it)
		a.verdict = &quest.Verdict{Outcome: quest.OutFail}
		if err := Record(ctx, input(a, i == 2)); err != nil {
			t.Fatal(err)
		}
		if it.Tries != i || (i == 2) != (it.State == quest.DONE) || w.outages != 0 {
			t.Fatalf("try %d: %+v", i, it)
		}
	}
}
