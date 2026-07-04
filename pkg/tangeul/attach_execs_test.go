//ff:func feature=tangeul type=helper control=iteration dimension=1 level=error
//ff:what TestAttachExecsBranches — attachExecs를 직접 호출해 전 분기 고정: 커피 케이스들은 exec 없는 노드 스킵·do/undo RunOn 부착·run 간선 Run 부착이 성공하고, 같은 노드에 run 간선을 중복시키면 runTarget 에러를 전파한다.

package tangeul

import "testing"

// TestAttachExecsBranches: attachExecs invoked directly — replaying assemble's
// second pass over the coffee cases succeeds (nodes without execs are skipped,
// do/undo execs attach a RunOn handler, run edges attach Run), and a duplicated
// run edge on one node propagates the runTarget error.
func TestAttachExecsBranches(t *testing.T) {
	d, _ := loadCoffee(t)

	build := func(t *testing.T) map[string]*caseRT {
		t.Helper()
		cases := make(map[string]*caseRT, len(d.AST.Cases))
		for _, c := range d.AST.Cases {
			rt, err := assembleCase(d.AST, c, d.reg, cases)
			if err != nil {
				t.Fatalf("assembleCase(%s): %v", c.Name, err)
			}
			cases[c.Name] = rt
		}
		return cases
	}

	// Success: the fixture cases cover exec-less nodes (skip), do/undo (RunOn),
	// and run edges (Run).
	cases := build(t)
	for _, c := range d.AST.Cases {
		if err := attachExecs(d.AST.Subject, c, cases[c.Name].nodes, d.reg, cases); err != nil {
			t.Fatalf("attachExecs(%s): %v", c.Name, err)
		}
	}

	// Error: duplicate a run exec on its node — runTarget rejects two run edges.
	cases = build(t)
	_, bad := dupRunExec(t, d.AST)
	if err := attachExecs(d.AST.Subject, bad, cases[bad.Name].nodes, d.reg, cases); err == nil {
		t.Fatal("attachExecs with duplicated run edge: want error, got nil")
	}
}
