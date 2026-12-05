//ff:func feature=llm type=adapter control=sequence level=error
//ff:what TestGeminiCompleteMarshalError — Temperature가 NaN이면 요청 본문 json.Marshal이 실패해 "marshal gemini request" 에러로 전파되는지 검증(네트워크 I/O 없이 결정적).

package llm

import (
	"math"
	"strings"
	"testing"
)

// TestGeminiCompleteMarshalError: a NaN Temperature is not representable in JSON, so
// json.Marshal of the request body fails before any request is built — deterministic
// coverage of the marshal-error branch.
func TestGeminiCompleteMarshalError(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "gk")
	nan := math.NaN()
	g := Gemini{Model: "m", BaseURL: "http://127.0.0.1:1", Temperature: &nan}
	_, err := g.Complete("a", "b")
	if err == nil {
		t.Fatal("Complete = nil error, want marshal error")
	}
	if !strings.Contains(err.Error(), "marshal gemini request") {
		t.Fatalf("err = %v, want marshal gemini request error", err)
	}
}
