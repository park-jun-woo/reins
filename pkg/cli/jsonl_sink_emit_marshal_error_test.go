//ff:func feature=cli type=helper control=sequence level=error
//ff:what Emit이 json.Marshal 실패 시(잘못된 json.RawMessage Payload) 에러를 내는지 검증한다 — 파일 열기 성공 후의 마샬 에러 분기 고정.

package cli

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestEmitMarshalError: Emit returns an error when the item cannot be marshaled —
// an invalid json.RawMessage Payload makes json.Marshal fail after the file was
// opened successfully, pinning the marshal-error branch.
func TestEmitMarshalError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.jsonl")
	sink := &jsonlSink{path: path}
	it := &quest.Item{Key: "a", State: quest.PASS, Payload: json.RawMessage("{invalid")}
	if err := sink.Emit(it); err == nil {
		t.Fatal("Emit with an unmarshalable payload: want error, got nil")
	}
}
