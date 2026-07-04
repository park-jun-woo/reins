//ff:func feature=tangeul type=helper control=sequence level=error
//ff:what TestAssembleBranches — assemble을 직접 호출해 분기 고정: 검증 통과 AST 재조립은 성공(케이스별 그래프 생성), 같은 노드에 run 간선을 중복시킨 AST는 attachExecs(runTarget) 에러를 전파한다.

package tangeul

import "testing"

// TestAssembleBranches: assemble invoked directly — a validated AST reassembles
// into a Doc with one graph per case, and an AST carrying a duplicated run edge
// on the same node propagates the attachExecs (runTarget) error.
func TestAssembleBranches(t *testing.T) {
	d, _ := loadCoffee(t)

	// Success: reassemble the already-validated AST with the same registry.
	doc, err := assemble(d.AST, d.reg)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if doc.Subject != d.AST.Subject || len(doc.cases) != len(d.AST.Cases) {
		t.Fatalf("doc = subject %q, %d cases; want %q, %d",
			doc.Subject, len(doc.cases), d.AST.Subject, len(d.AST.Cases))
	}

	// attachExecs error: duplicate a run exec on its node (two RunGraphs per node
	// is unsupported), then reassemble.
	ci, bad := dupRunExec(t, d.AST)
	d.AST.Cases[ci] = bad
	if _, err := assemble(d.AST, d.reg); err == nil {
		t.Fatal("assemble with duplicated run edge: want error, got nil")
	}
}
