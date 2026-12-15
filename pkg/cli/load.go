//ff:func feature=cli type=helper control=sequence
//ff:what Load — loads the on-disk session without creating or modifying it.

package cli

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Load loads the on-disk session without creating or modifying it.
func Load(ctx toulmin.Context, b toulmin.Backing) error {
	session, err := toulmin.Arg[string](ctx, b, "session")
	if err != nil {
		return err
	}
	out, err := toulmin.Arg[string](ctx, b, "out")
	if err != nil {
		return err
	}

	s, err := loadSession(session)
	if err != nil {
		return err
	}
	return b.Set(ctx, "store", &turnRuntime{s: s, sessionPath: session, outPath: out})
}
