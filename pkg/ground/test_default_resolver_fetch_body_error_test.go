//ff:func feature=ground type=helper control=sequence
//ff:what defaultResolver.Fetch 본문 읽기 에러 경로 증명 — 2xx이지만 Content-Length보다 짧은 본문(조기 종료)으로 io.ReadAll이 unexpected EOF를 내면 Fetch가 에러를 전파하는지 결정적으로 커버한다(루프백, 외부 네트워크 없음).

package ground

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestDefaultResolverFetchBodyError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Declare more bytes than we send, then return: the client's io.ReadAll
		// hits an unexpected EOF after the 200 status was already accepted.
		w.Header().Set("Content-Length", strconv.Itoa(1024))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("short"))
	}))
	defer srv.Close()

	r := newDefaultResolver()
	body, err := r.Fetch(srv.URL)
	if err == nil {
		t.Fatalf("Fetch truncated body: err=nil want read error")
	}
	if body != "" {
		t.Fatalf("Fetch truncated body: body=%q want empty", body)
	}
}
