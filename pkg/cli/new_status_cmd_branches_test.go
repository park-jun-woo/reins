//ff:func feature=cli type=helper control=sequence level=error
//ff:what TestNewStatusCmdBranches — newStatusCmd를 직접 호출해 status 서브커맨드의 전 분기 고정: 상태별 집계+TOTAL 출력, loader 에러 전파.

package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/park-jun-woo/reins/pkg/quest"
)

// TestNewStatusCmdBranches: both branches of newStatusCmd's RunE, exercised by
// invoking the constructed cobra command directly — the tally lists every state
// plus TOTAL, and a failing loader propagates its error.
func TestNewStatusCmdBranches(t *testing.T) {
	exec := func(t *testing.T, load sessionLoader) (string, error) {
		t.Helper()
		cmd := newStatusCmd(load)
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SetArgs(nil)
		err := cmd.Execute()
		return buf.String(), err
	}

	t.Run("tally", func(t *testing.T) {
		got, err := exec(t, func() (*quest.Session, error) {
			s := quest.New()
			s.Items = append(s.Items,
				&quest.Item{Key: "a", State: quest.PASS},
				&quest.Item{Key: "b", State: quest.TODO},
			)
			return s, nil
		})
		if err != nil {
			t.Fatalf("execute: %v", err)
		}
		if !strings.Contains(got, "PASS     1") || !strings.Contains(got, "TODO     1") {
			t.Fatalf("tally = %q", got)
		}
		if !strings.Contains(got, "TOTAL    2") {
			t.Fatalf("total = %q", got)
		}
	})

	t.Run("load error", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := exec(t, func() (*quest.Session, error) { return nil, boom })
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want loader error", err)
		}
	})
}
