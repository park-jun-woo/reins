//ff:func feature=cli type=helper control=sequence level=error
//ff:what 수동 제출은 파일 경로를 보존하고 명시적인 - 만 표준입력에서 읽는다.

package cli

import (
	"io"
	"os"
)

func readSubmission(reader io.Reader, path string) ([]byte, error) {
	switch path {
	case "":
		return []byte{}, nil
	case "-":
		return io.ReadAll(reader)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, &os.PathError{Op: "submit", Path: path, Err: os.ErrInvalid}
	}
	return []byte(path), nil
}
