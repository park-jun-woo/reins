//ff:func feature=llm type=adapter control=sequence level=error
//ff:what TestDoOllamaRequestBranches — doOllamaRequest 전송·파싱 전 분기 고정(루프백 httptest, 외부 네트워크 없음): 성공(message.content 반환), POST 실패(불정 URL), 본문 읽기 실패(Content-Length 초과 선언), 비-200 상태, JSON 파싱 실패.

package llm

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// TestDoOllamaRequestBranches: every branch of doOllamaRequest after marshal —
// success returns message.content; a malformed URL fails the POST; a truncated
// body (Content-Length over-declared) fails the read; a non-200 status and an
// unparsable body each surface as errors.
func TestDoOllamaRequestBranches(t *testing.T) {
	serve := func(h http.HandlerFunc) *httptest.Server {
		srv := httptest.NewServer(h)
		t.Cleanup(srv.Close)
		return srv
	}

	t.Run("success", func(t *testing.T) {
		srv := serve(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"message":{"content":"hi"}}`))
		})
		got, err := doOllamaRequest(srv.URL, map[string]string{"model": "m"})
		if err != nil {
			t.Fatalf("doOllamaRequest: %v", err)
		}
		if got != "hi" {
			t.Fatalf("content = %q, want hi", got)
		}
	})

	t.Run("post error", func(t *testing.T) {
		if _, err := doOllamaRequest("http://127.0.0.1:0/never", map[string]string{}); err == nil {
			t.Fatal("err = nil, want POST error")
		}
	})

	t.Run("read error", func(t *testing.T) {
		srv := serve(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", strconv.Itoa(1024))
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("short"))
		})
		if _, err := doOllamaRequest(srv.URL, map[string]string{}); err == nil {
			t.Fatal("err = nil, want body read error")
		}
	})

	t.Run("non-200", func(t *testing.T) {
		srv := serve(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		})
		if _, err := doOllamaRequest(srv.URL, map[string]string{}); err == nil {
			t.Fatal("err = nil, want status error")
		}
	})

	t.Run("parse error", func(t *testing.T) {
		srv := serve(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("{not json"))
		})
		if _, err := doOllamaRequest(srv.URL, map[string]string{}); err == nil {
			t.Fatal("err = nil, want parse error")
		}
	})
}
