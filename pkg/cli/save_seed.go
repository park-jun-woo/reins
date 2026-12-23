//ff:func feature=cli type=helper control=iteration dimension=1
//ff:what saveSeed — writes scan output for both CLI entrypoints.

package cli

import (
	"fmt"
	"io"

	"github.com/park-jun-woo/reins/pkg/quest"
)

func saveSeed(s *quest.Session, items []*quest.Item, path string, out io.Writer) error {
	existing := make(map[string]bool, len(s.Items))
	for _, it := range s.Items {
		existing[it.Key] = true
	}
	added, skipped := 0, 0
	for _, it := range items {
		if existing[it.Key] {
			skipped++
			continue
		}
		existing[it.Key] = true
		s.Items = append(s.Items, it)
		added++
	}
	if err := s.Save(path); err != nil {
		return err
	}
	if skipped > 0 {
		fmt.Fprintf(out, "seeded %d item(s) (skipped %d duplicate(s)); %d total\n", added, skipped, len(s.Items))
	} else {
		fmt.Fprintf(out, "seeded %d item(s); %d total\n", added, len(s.Items))
	}
	return nil
}
