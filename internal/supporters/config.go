// Package supporters loads a provider configuration and extracts the set of
// active supporters from each provider's exported member file.
package supporters

import (
	"encoding/json"
	"fmt"
	"os"
)

// Filter selects which records count as "active". Column references a logical
// column key from Provider.Columns; a record is kept when that column's value
// equals Value (case-insensitive, trimmed). When nil, every record is kept.
type Filter struct {
	Column string `json:"column"`
	Value  string `json:"value"`
}

// Provider describes how to read a single supporter export. Columns maps a
// logical name to the header as it appears in the file; Target and Filter.Column
// reference those logical names rather than raw headers.
type Provider struct {
	Name    string            `json:"name"`
	Match   string            `json:"match"`
	Format  string            `json:"format"` // "csv" or "xlsx"
	Sheet   string            `json:"sheet"`  // worksheet name, xlsx only
	Columns map[string]string `json:"columns"`
	Target  string            `json:"target"`
	Filter  *Filter           `json:"filter,omitempty"`
}

// Config is the top-level config.json structure.
type Config struct {
	Providers []Provider `json:"providers"`
}

func (p Provider) validate() error {
	switch p.Format {
	case "csv":
	case "xlsx":
		if p.Sheet == "" {
			return fmt.Errorf("provider %q: format xlsx requires a sheet", p.Name)
		}
	default:
		return fmt.Errorf("provider %q: unknown format %q (want csv or xlsx)", p.Name, p.Format)
	}
	if p.Match == "" {
		return fmt.Errorf("provider %q: match pattern is required", p.Name)
	}
	if p.Target == "" {
		return fmt.Errorf("provider %q: target is required", p.Name)
	}
	if _, ok := p.Columns[p.Target]; !ok {
		return fmt.Errorf("provider %q: target %q is not defined in columns", p.Name, p.Target)
	}
	if p.Filter != nil {
		if _, ok := p.Columns[p.Filter.Column]; !ok {
			return fmt.Errorf("provider %q: filter column %q is not defined in columns", p.Name, p.Filter.Column)
		}
	}
	return nil
}

// LoadConfig reads and validates the provider config from path.
func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if len(cfg.Providers) == 0 {
		return nil, fmt.Errorf("%s defines no providers", path)
	}
	for _, p := range cfg.Providers {
		if err := p.validate(); err != nil {
			return nil, err
		}
	}
	return &cfg, nil
}
