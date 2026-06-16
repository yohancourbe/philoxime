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
		content  string
		want     []string
	}{
		{
			name: "filter keeps only matching rows",
			provider: Provider{
				Name:    "patreon",
				Format:  "csv",
				Columns: map[string]string{"name": "Name", "status": "Patron Status"},
				Target:  "name",
				Filter:  &Filter{Column: "status", Value: "Active patron"},
			},
			content: "Name,Patron Status\nAlice,Active patron\nBob,Former patron\nCarol,Active patron\n",
			want:    []string{"Alice", "Carol"},
		},
		{
			name: "no filter keeps every row",
			provider: Provider{
				Name:    "tipee",
				Format:  "csv",
				Columns: map[string]string{"name": "Pseudonyme"},
				Target:  "name",
			},
			content: "Pseudonyme\nAlice\nBob\n",
			want:    []string{"Alice", "Bob"},
		},
		{
			name: "filter is case-insensitive and trimmed",
			provider: Provider{
				Name:    "patreon",
				Format:  "csv",
				Columns: map[string]string{"name": "Name", "status": "Patron Status"},
				Target:  "name",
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
				Columns: map[string]string{"name": "Nom complet"},
				Target:  "name",
			},
			content: "NOM COMPLET\nAlice\n",
			want:    []string{"Alice"},
		},
		{
			name: "missing target column yields empty names",
			provider: Provider{
				Name:    "x",
				Format:  "csv",
				Columns: map[string]string{"name": "Absent"},
				Target:  "name",
			},
			content: "Other\nAlice\n",
			want:    []string{""},
		},
		{
			name: "header only yields no records",
			provider: Provider{
				Name:    "x",
				Format:  "csv",
				Columns: map[string]string{"name": "Name"},
				Target:  "name",
			},
			content: "Name\n",
			want:    []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTempFile(t, "data.csv", tt.content)
			got, err := ProcessProvider(tt.provider, path)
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
	p := Provider{Name: "x", Format: "csv", Columns: map[string]string{"name": "Name"}, Target: "name"}
	if _, err := ProcessProvider(p, path); err == nil {
		t.Error("expected error for file with no rows, got nil")
	}
}
