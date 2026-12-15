//ff:type feature=cli type=model
//ff:what attempt — carries one fresh gate decision, never shared across retries.

package cli

import (
	"github.com/park-jun-woo/reins/pkg/quest"
)

type attempt struct {
	run           *workflow
	item          *quest.Item
	approved      bool
	verdict       *quest.Verdict
	generationErr error
	recorded      bool
}
