//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what - 만 표준입력을 소비한다.

package cli

import (
	"strings"
	"testing"
)

func TestReadSubmissionStdin(t *testing.T) {
	input := strings.NewReader("from stdin")
	if got, err := readSubmission(input, ""); err != nil || len(got) != 0 {
		t.Fatalf("omitted input: %q %v", got, err)
	}
	if got, err := readSubmission(input, "-"); err != nil || string(got) != "from stdin" {
		t.Fatalf("stdin: %q %v", got, err)
	}
}
