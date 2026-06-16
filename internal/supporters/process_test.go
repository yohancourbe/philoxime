package supporters

import (
	"reflect"
	"testing"
)

func TestReadRows(t *testing.T) {
	t.Run("csv", func(t *testing.T) {
		path := writeTempFile(t, "data.csv", "name,email\nAlice,a@x.com\n")
		rows, err := readRows(Provider{Format: "csv"}, path)
		if err != nil {
			t.Fatalf("readRows: unexpected error: %v", err)
		}
		want := [][]string{{"name", "email"}, {"Alice", "a@x.com"}}
		if !reflect.DeepEqual(rows, want) {
			t.Errorf("readRows() = %v, want %v", rows, want)
		}
	})

	t.Run("csv with wrong extension", func(t *testing.T) {
		path := writeTempFile(t, "data.txt", "name\nAlice\n")
		if _, err := readRows(Provider{Format: "csv"}, path); err == nil {
			t.Error("expected extension error, got nil")
		}
	})

	t.Run("xlsx with wrong extension", func(t *testing.T) {
		path := writeTempFile(t, "data.csv", "x")
		if _, err := readRows(Provider{Format: "xlsx", Sheet: "S"}, path); err == nil {
			t.Error("expected extension error, got nil")
		}
	})

	t.Run("unknown format", func(t *testing.T) {
		if _, err := readRows(Provider{Format: "json"}, "data.json"); err == nil {
			t.Error("expected unknown-format error, got nil")
		}
	})
}

func TestProcessProvider(t *testing.T) {
	tests := []struct {
		name     string
		provider Provider
		pattern  string // defaults to "#name" when empty
		content  string
		want     []string
	}{
		{
			name: "filter keeps only matching rows",
			provider: Provider{
				Name:    "patreon",
				Format:  "csv",
				Columns: Columns{Name: "Name", Status: "Patron Status"},
				Filter:  &Filter{Column: "status", Value: "Active patron"},
			},
			content: "Name,Patron Status\nAlice,Active patron\nBob,Former patron\nCarol,Active patron\n",
			want:    []string{"Alice", "Carol"},
		},
		{
			name: "pattern formats each record",
			provider: Provider{
				Name:    "patreon",
				Format:  "csv",
				Columns: Columns{Name: "Name", Email: "Email", Status: "Patron Status"},
				Filter:  &Filter{Column: "status", Value: "Active patron"},
			},
			pattern: "#name (#email)",
			content: "Name,Email,Patron Status\nAlice,alice@x.com,Active patron\nBob,bob@x.com,Former patron\n",
			want:    []string{"Alice (alice@x.com)"},
		},
		{
			name: "no filter keeps every row",
			provider: Provider{
				Name:    "tipee",
				Format:  "csv",
				Columns: Columns{Name: "Pseudonyme"},
			},
			content: "Pseudonyme\nAlice\nBob\n",
			want:    []string{"Alice", "Bob"},
		},
		{
			name: "filter is case-insensitive and trimmed",
			provider: Provider{
				Name:    "patreon",
				Format:  "csv",
				Columns: Columns{Name: "Name", Status: "Patron Status"},
				Filter:  &Filter{Column: "status", Value: "Active patron"},
			},
			content: "Name,Patron Status\nAlice,  ACTIVE PATRON  \n",
			want:    []string{"Alice"},
		},
		{
			name: "header matched case-insensitively via normalize",
			provider: Provider{
				Name:    "ulule",
				Format:  "csv",
				Columns: Columns{Name: "Nom complet"},
			},
			content: "NOM COMPLET\nAlice\n",
			want:    []string{"Alice"},
		},
		{
			name: "missing name column yields empty records",
			provider: Provider{
				Name:    "x",
				Format:  "csv",
				Columns: Columns{Name: "Absent"},
			},
			content: "Other\nAlice\n",
			want:    []string{""},
		},
		{
			name: "header only yields no records",
			provider: Provider{
				Name:    "x",
				Format:  "csv",
				Columns: Columns{Name: "Name"},
			},
			content: "Name\n",
			want:    []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pattern := tt.pattern
			if pattern == "" {
				pattern = "#name"
			}
			path := writeTempFile(t, "data.csv", tt.content)
			got, err := ProcessProvider(tt.provider, pattern, path)
			if err != nil {
				t.Fatalf("ProcessProvider: unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ProcessProvider() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestProcessProviderEmptyFile(t *testing.T) {
	path := writeTempFile(t, "data.csv", "")
	p := Provider{Name: "x", Format: "csv", Columns: Columns{Name: "Name"}}
	if _, err := ProcessProvider(p, "#name", path); err == nil {
		t.Error("expected error for file with no rows, got nil")
	}
}
