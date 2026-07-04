//ff:type feature=tangeul type=model
//ff:what tangeul 패키지 개요 + Doc 런타임 핸들. TANGEUL(.md) 문서를 재컴파일 없이 런타임에 파싱·전량 검사·케이스별 toulmin.Graph로 조립한 결과를 담는다. Subject/AST는 공개, cases(조립된 그래프+바인딩)·reg(심볼 registry)는 내부. Run/RunCase/EvaluateCase가 실행 진입점.

// Package tangeul is the reins runtime loader for TANGEUL (.md) documents.
//
// It parses a document with toulmin's ko codec, validates its structure, checks
// every backtick symbol against a Registry (predicate/action namespaces), and
// assembles one *toulmin.Graph per case — the runtime mirror of toulmin's
// tangl/gen codegen. Unlike codegen, a document edit takes effect without a
// recompile: symbols bind to Go functions through the Registry, and an unknown
// symbol is a load-time error (no runtime surprise).
//
// The heavy toulmin dependency is isolated here: pkg/gate and pkg/quest do NOT
// import this package. pkg/cli links it from Phase004 (the turn document becomes
// every quest's shared framework procedure).
package tangeul

import (
	"github.com/park-jun-woo/toulmin/pkg/tangl/ast"
)

// Doc is a loaded TANGEUL document: the runtime handle over its parsed AST and
// the per-case toulmin graphs assembled from it. Subject and AST are public;
// cases (assembled graphs + node bindings) and reg (the symbol registry) are
// internal. Execution flows through Run, RunCase, and EvaluateCase.
type Doc struct {
	Subject string
	AST     *ast.Document
	cases   map[string]*caseRT
	reg     *Registry
}
