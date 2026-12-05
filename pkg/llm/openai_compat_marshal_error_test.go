//ff:func feature=llm type=adapter control=sequence level=error
//ff:what TestOpenAICompatMarshalError — Temperature가 NaN이면 요청 본문 json.Marshal이 실패해 "marshal <backend> request" 에러로 전파되는지 검증(네트워크 I/O 없이 결정적).

package llm

import (
	"math"
	"strings"
	"testing"
)

// TestOpenAICompatMarshalError: a NaN Temperature is not representable in JSON, so
// json.Marshal of the request body fails before any request is built — deterministic
// coverage of the marshal-error branch.
func TestOpenAICompatMarshalError(t *testing.T) {
	t.Setenv("XAI_API_KEY", "tok")
	nan := math.NaN()
	o := OpenAICompat{URL: "http://127.0.0.1:1", Backend: "xai", Model: "grok", Temperature: &nan}
	_, err := o.Complete("a", "b")
	if err == nil {
		t.Fatal("Complete = nil error, want marshal error")
	}
	if !strings.Contains(err.Error(), "marshal xai request") {
		t.Fatalf("err = %v, want marshal xai request error", err)
	}
}
