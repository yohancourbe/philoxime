// Package supporters loads a provider configuration and extracts the set of
// active supporters from each provider's exported member file.
package supporters

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

// patternToken matches a #<column> placeholder in a pattern, e.g. the "#name"
// and "#email" in "#name (#email)".
var patternToken = regexp.MustCompile(`#(\w+)`)

// knownColumns are the logical columns philoxime understands. Every provider
// maps these to its own file headers; patterns and filters may only reference
// these keys.
var knownColumns = map[string]bool{"name": true, "email": true, "status": true}

// Defaults applied when the corresponding Output field is omitted.
const (
	defaultPattern   = "#name" // collect the name alone
	defaultSeparator = ", "    // between supporters in the printed list
)

// Columns maps the logical columns philoxime understands to the headers as they
// appear in a provider's export. Any field may be empty if that provider's file
// does not carry the column.
type Columns struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

// header returns the configured file header for a logical column key.
func (c Columns) header(logical string) string {
	switch logical {
	case "name":
		return c.Name
	case "email":
		return c.Email
	case "status":
		return c.Status
	default:
		return ""
	}
}

// Filter selects which records count as "active". Column is one of the logical
// column keys (name, email, status); a record is kept when that column's value
// equals Value (case-insensitive, trimmed). When nil, every record is kept.
type Filter struct {
	Column string `json:"column"`
	Value  string `json:"value"`
}

// Provider describes how to read a single supporter export.
type Provider struct {
	Name    string  `json:"name"`
	Match   string  `json:"match"`
	Format  string  `json:"format"` // "csv" or "xlsx"
	Sheet   string  `json:"sheet"`  // worksheet name, xlsx only
	Columns Columns `json:"columns"`
	Filter  *Filter `json:"filter,omitempty"`
}

// Output controls how the merged active-supporter set is rendered. Pattern
// formats each record using #column placeholders (shared by every provider);
// Separator is placed between records in the printed list.
type Output struct {
	Pattern   string `json:"pattern"`
	Separator string `json:"separator"`
}

// Config is the top-level config.json structure.
type Config struct {
	Output    Output     `json:"output"`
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
	if p.Columns.Name == "" {
		return fmt.Errorf("provider %q: columns.name is required", p.Name)
	}
	if p.Filter != nil {
		if !knownColumns[p.Filter.Column] {
			return fmt.Errorf("provider %q: filter column %q must be one of name, email, status", p.Name, p.Filter.Column)
		}
		if p.Columns.header(p.Filter.Column) == "" {
			return fmt.Errorf("provider %q: filter column %q has no header configured in columns", p.Name, p.Filter.Column)
		}
	}
	return nil
}

// render produces the output string for one record using pattern. get resolves a
// logical column key to its value in the record; each #column placeholder is
// replaced by that column's value.
func render(pattern string, get func(logical string) string) string {
	return patternToken.ReplaceAllStringFunc(pattern, func(tok string) string {
		return get(tok[1:]) // drop the leading '#'
	})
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
	if cfg.Output.Pattern == "" {
		cfg.Output.Pattern = defaultPattern
	}
	if cfg.Output.Separator == "" {
		cfg.Output.Separator = defaultSeparator
	}
	for _, m := range patternToken.FindAllStringSubmatch(cfg.Output.Pattern, -1) {
		if !knownColumns[m[1]] {
			return nil, fmt.Errorf("pattern references unknown column %q (want name, email, status)", m[1])
		}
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
