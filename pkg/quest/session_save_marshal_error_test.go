//ff:func feature=quest type=helper control=sequence level=error
//ff:what Save가 직렬화 불가 Meta 값(채널)으로 MarshalIndent가 실패하면 파일을 쓰지 않고 에러를 전파하는지 검증한다.

package quest

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSessionSaveMarshalError: an unmarshalable Meta value (a channel) makes
// MarshalIndent fail — Save surfaces the error and writes no file.
func TestSessionSaveMarshalError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	s := New()
	s.SetMeta("bad", make(chan int))
	if err := s.Save(path); err == nil {
		t.Fatal("Save with unmarshalable Meta: want error, got nil")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("session file unexpectedly exists after failed marshal (stat err = %v)", err)
	}
}
