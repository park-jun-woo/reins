//ff:func feature=cli type=helper control=sequence
//ff:what Approve — marks this attempt when the consumer case has a positive verdict.

package cli

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

// Approve marks this attempt when the consumer case has a positive verdict.
func Approve(ctx tangine.Context, b tangine.Backing) error {
	a, err := tangine.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}

	a.approved = true
	return nil
}
