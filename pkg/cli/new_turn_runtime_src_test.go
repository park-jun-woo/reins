//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestNewTurnRuntimeSrc — 소스 기반 조립(정상 문서→doc 채움, 미등록 심볼 문서→Load 에러 전파; registry 중복 에러 분기는 고정 표라 구성상 도달 불가)을 고정한다.

package cli

import (
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewTurnRuntimeSrc pins the source-based assembly: a well-formed document loads
// with rt.doc filled, and a document referencing an unregistered symbol propagates the
// Load failure. The buildTurnRegistry error branch is unreachable by construction (the
// registration table is fixed and duplicate-free).
func TestNewTurnRuntimeSrc(t *testing.T) {
	s := quest.New()
	rt, err := newTurnRuntimeSrc(turnMD, stubDef{}, nil, s, "sp", "op", nil)
	if err != nil {
		t.Fatalf("newTurnRuntimeSrc(turnMD) = %v, want nil", err)
	}
	if rt.doc == nil {
		t.Fatal("rt.doc is nil after a successful load")
	}
	if _, err := newTurnRuntimeSrc([]byte("# 깨진 문서\n"), stubDef{}, nil, s, "sp", "op", nil); err == nil {
		t.Fatal("newTurnRuntimeSrc(broken doc) = nil error, want a load failure")
	}
}
