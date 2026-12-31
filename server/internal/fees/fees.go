// Package fees is the server-side price list. The app only says WHICH fees a student
// is paying; the amount charged always comes from here, so a modified app cannot pay 1 XAF for tuition.
package fees

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
)

//go:embed default_fees.json
var defaultJSON []byte

type Catalog struct{ prices map[string]int64 }

// Load reads the catalog from path, or the embedded default when path is empty.
func Load(path string) (*Catalog, error) {
	raw := defaultJSON
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	m := map[string]int64{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("fees file: %w", err)
	}
	for id, p := range m {
		if p <= 0 {
			return nil, fmt.Errorf("fee %q has a non-positive price", id)
		}
	}
	return &Catalog{prices: m}, nil
}

// Total sums the given fee ids. Unknown or repeated ids are an error.
func (c *Catalog) Total(ids []string) (int64, error) {
	seen := map[string]bool{}
	var total int64
	for _, id := range ids {
		if seen[id] {
			return 0, fmt.Errorf("fee %q listed twice", id)
		}
		seen[id] = true
		p, ok := c.prices[id]
		if !ok {
			return 0, fmt.Errorf("unknown fee %q", id)
		}
		total += p
	}
	return total, nil
}
