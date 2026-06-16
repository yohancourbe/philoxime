package supporters

import (
	"path/filepath"
	"strings"
	"testing"
)

func validCSVProvider() Provider {
	return Provider{
		Name:    "patreon",
		Match:   "(?i)patreon",
		Format:  "csv",
		Columns: Columns{Name: "Name", Status: "Patron Status"},
		Filter:  &Filter{Column: "status", Value: "Active patron"},
	}
}

func TestProviderValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Provider)
		wantErr string // substring expected in error; "" means no error
	}{
		{"valid csv", func(p *Provider) {}, ""},
		{
			name:   "valid xlsx with sheet",
			mutate: func(p *Provider) { p.Format = "xlsx"; p.Sheet = "Membres" },
		},
		{
			name:    "xlsx without sheet",
			mutate:  func(p *Provider) { p.Format = "xlsx"; p.Sheet = "" },
			wantErr: "requires a sheet",
		},
		{
			name:    "unknown format",
			mutate:  func(p *Provider) { p.Format = "json" },
			wantErr: "unknown format",
		},
		{
			name:    "empty match",
			mutate:  func(p *Provider) { p.Match = "" },
			wantErr: "match pattern is required",
		},
		{
			name:    "missing name column",
			mutate:  func(p *Provider) { p.Columns.Name = "" },
			wantErr: "columns.name is required",
		},
		{
			name:    "filter column not a known column",
			mutate:  func(p *Provider) { p.Filter = &Filter{Column: "ghost", Value: "x"} },
			wantErr: "must be one of name, email, status",
		},
		{
			name:    "filter column has no header configured",
			mutate:  func(p *Provider) { p.Columns.Status = ""; p.Filter = &Filter{Column: "status", Value: "x"} },
			wantErr: "has no header configured",
		},
		{
			name:   "nil filter is allowed",
			mutate: func(p *Provider) { p.Filter = nil },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validCSVProvider()
			tt.mutate(&p)
			err := p.validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("validate() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validate() expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("validate() error = %q, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		content := `{
			"output": {"pattern": "#name (#email)", "separator": " | "},
			"providers": [
				{
					"name": "patreon",
					"match": "(?i)patreon",
					"format": "csv",
					"columns": {"name": "Name", "email": "Email", "status": "Patron Status"},
					"filter": {"column": "status", "value": "Active patron"}
				}
			]
		}`
		path := writeTempFile(t, "config.json", content)
		cfg, err := LoadConfig(path)
		if err != nil {
			t.Fatalf("LoadConfig: unexpected error: %v", err)
		}
		if cfg.Output.Pattern != "#name (#email)" {
			t.Errorf("pattern = %q, want %q", cfg.Output.Pattern, "#name (#email)")
		}
		if cfg.Output.Separator != " | " {
			t.Errorf("separator = %q, want %q", cfg.Output.Separator, " | ")
		}
		if len(cfg.Providers) != 1 {
			t.Fatalf("got %d providers, want 1", len(cfg.Providers))
		}
		if cfg.Providers[0].Name != "patreon" {
			t.Errorf("provider name = %q, want %q", cfg.Providers[0].Name, "patreon")
		}
	})

	t.Run("output defaults applied when omitted", func(t *testing.T) {
		content := `{"providers":[{"name":"x","match":"x","format":"csv","columns":{"name":"Name"}}]}`
		path := writeTempFile(t, "config.json", content)
		cfg, err := LoadConfig(path)
		if err != nil {
			t.Fatalf("LoadConfig: unexpected error: %v", err)
		}
		if cfg.Output.Pattern != "#name" {
			t.Errorf("default pattern = %q, want %q", cfg.Output.Pattern, "#name")
		}
		if cfg.Output.Separator != ", " {
			t.Errorf("default separator = %q, want %q", cfg.Output.Separator, ", ")
		}
	})

	t.Run("pattern references unknown column", func(t *testing.T) {
		content := `{"output":{"pattern":"#ghost"},"providers":[{"name":"x","match":"x","format":"csv","columns":{"name":"Name"}}]}`
		_, err := LoadConfig(writeTempFile(t, "config.json", content))
		if err == nil || !strings.Contains(err.Error(), "unknown column") {
			t.Errorf("expected unknown-column error, got %v", err)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, err := LoadConfig(filepath.Join(t.TempDir(), "nope.json")); err == nil {
			t.Error("expected error for missing file, got nil")
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		path := writeTempFile(t, "config.json", "{not json")
		_, err := LoadConfig(path)
		if err == nil || !strings.Contains(err.Error(), "parsing") {
			t.Errorf("expected parsing error, got %v", err)
		}
	})

	t.Run("no providers", func(t *testing.T) {
		path := writeTempFile(t, "config.json", `{"providers": []}`)
		_, err := LoadConfig(path)
		if err == nil || !strings.Contains(err.Error(), "no providers") {
			t.Errorf("expected no-providers error, got %v", err)
		}
	})

	t.Run("propagates validation error", func(t *testing.T) {
		path := writeTempFile(t, "config.json", `{"providers":[{"name":"x","format":"csv"}]}`)
		if _, err := LoadConfig(path); err == nil {
			t.Error("expected validation error, got nil")
		}
	})
}
