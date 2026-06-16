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
		Columns: map[string]string{"name": "Name", "status": "Patron Status"},
		Target:  "name",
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
			name:    "empty target",
			mutate:  func(p *Provider) { p.Target = "" },
			wantErr: "target is required",
		},
		{
			name:    "target not in columns",
			mutate:  func(p *Provider) { p.Target = "missing" },
			wantErr: "is not defined in columns",
		},
		{
			name:    "filter column not in columns",
			mutate:  func(p *Provider) { p.Filter = &Filter{Column: "ghost", Value: "x"} },
			wantErr: "filter column",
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
			"providers": [
				{
					"name": "patreon",
					"match": "(?i)patreon",
					"format": "csv",
					"columns": {"name": "Name", "status": "Patron Status"},
					"target": "name",
					"filter": {"column": "status", "value": "Active patron"}
				}
			]
		}`
		path := writeTempFile(t, "config.json", content)
		cfg, err := LoadConfig(path)
		if err != nil {
			t.Fatalf("LoadConfig: unexpected error: %v", err)
		}
		if len(cfg.Providers) != 1 {
			t.Fatalf("got %d providers, want 1", len(cfg.Providers))
		}
		if cfg.Providers[0].Name != "patreon" {
			t.Errorf("provider name = %q, want %q", cfg.Providers[0].Name, "patreon")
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
