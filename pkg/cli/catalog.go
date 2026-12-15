//ff:func feature=cli type=helper control=sequence
//ff:what Catalog — prints rule identities and severity from the consumer.

package cli

import (
	"os"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// Catalog prints rule identities and severity from the consumer.
func Catalog(ctx toulmin.Context, b toulmin.Backing) error {
	def, err := toulmin.Arg[gate.Definition](ctx, b, "def")
	if err != nil {
		return err
	}

	return printCatalog(def, os.Stdout)
}
