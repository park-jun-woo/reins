//ff:func feature=cli type=helper control=sequence
//ff:what Approve — marks this attempt when the consumer case has a positive verdict.

package cli

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Approve marks this attempt when the consumer case has a positive verdict.
func Approve(ctx toulmin.Context, b toulmin.Backing) error {
	a, err := toulmin.Arg[*attempt](ctx, b, "turn")
	if err != nil {
		return err
	}

	a.approved = true
	return nil
}
