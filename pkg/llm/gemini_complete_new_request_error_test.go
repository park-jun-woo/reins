//ff:func feature=llm type=adapter control=sequence level=error
//ff:what TestGeminiCompleteNewRequestError — BaseURL 미지정(기본 endpoint 채택 분기) + 제어문자 포함 Model로 http.NewRequest가 URL 파싱 에러를 내는지 검증(네트워크 I/O 없이 결정적).

package llm

import (
	"strings"
	"testing"
)

// TestGeminiCompleteNewRequestError: with an empty BaseURL (adopting the default
// endpoint) and a model name carrying a control character, http.NewRequest fails
// URL parsing before any network I/O — deterministic coverage of the
// create-request error branch and the default-base fallback.
func TestGeminiCompleteNewRequestError(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "gk")
	g := Gemini{Model: "m\ndel"}
	_, err := g.Complete("a", "b")
	if err == nil {
		t.Fatal("Complete = nil error, want create-request error")
	}
	if !strings.Contains(err.Error(), "create gemini request") {
		t.Fatalf("err = %v, want create gemini request error", err)
	}
}
