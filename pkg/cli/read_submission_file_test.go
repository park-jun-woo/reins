//ff:func feature=cli type=helper control=sequence level=error
//ff:what readSubmission이 구체 경로에서 파일 경로를 보존하는지 검증한다.

package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReadSubmissionFile: a named submission preserves its path.
func TestReadSubmissionFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub.txt")
	if err := os.WriteFile(path, []byte("from file"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := readSubmission(nil, path)
	if err != nil {
		t.Fatalf("readSubmission: %v", err)
	}
	if string(got) != path {
		t.Fatalf("readSubmission = %q, want file path", got)
	}
}
