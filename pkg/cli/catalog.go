//ff:func feature=cli type=helper control=sequence
//ff:what Catalog — prints rule identities and severity from the consumer.

package cli

import (
	"os"

	"github.com/park-jun-woo/tomun/pkg/gate"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// Catalog prints rule identities and severity from the consumer.
func Catalog(ctx tangine.Context, b tangine.Backing) error {
	def, err := tangine.Arg[gate.Definition](ctx, b, "def")
	if err != nil {
		return err
	}

	return printCatalog(def, os.Stdout)
}
