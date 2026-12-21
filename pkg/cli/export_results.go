//ff:func feature=cli type=helper control=sequence
//ff:what Export — appends unexported terminal items and checkpoints their emitted flags.

package cli

import (
	"fmt"
	"os"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// Export appends unexported terminal items and checkpoints their emitted flags.
func Export(ctx tangine.Context, b tangine.Backing) error {
	rt, err := tangine.Arg[*turnRuntime](ctx, b, "store")
	if err != nil {
		return err
	}

	sink, err := newJSONLSink(rt.outPath)
	if err != nil {
		return err
	}
	n, err := exportAndSave(rt.s, sink, rt.sessionPath)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout, "exported %d new record(s) to %s\n", n, rt.outPath)
	return err
}
