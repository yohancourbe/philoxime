package supporters

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCheckExt(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
		wantOK   bool
	}{
		{"matching lowercase", "data.csv", ".csv", true},
		{"matching uppercase", "DATA.CSV", ".csv", true},
		{"matching mixed case", "Data.Csv", ".csv", true},
		{"matching xlsx", "report.xlsx", ".xlsx", true},
		{"wrong extension", "data.txt", ".csv", false},
		{"no extension", "data", ".csv", false},
		{"path with directory", "a/b/c/data.csv", ".csv", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkExt(tt.path, tt.expected)
			if tt.wantOK && err != nil {
				t.Errorf("checkExt(%q, %q) unexpected error: %v", tt.path, tt.expected, err)
			}
			if !tt.wantOK && err == nil {
				t.Errorf("checkExt(%q, %q) expected error, got nil", tt.path, tt.expected)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"lowercases", "HELLO", "hello"},
		{"trims whitespace", "  hello  ", "hello"},
		{"trims and lowercases", "  Nom Complet  ", "nom complet"},
		{"replaces non-breaking space", "e mail", "e mail"},
		{"already normal", "email", "email"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalize(tt.in); got != tt.want {
				t.Errorf("normalize(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// writeTempFile writes content to a uniquely named file in a temp dir and
// returns its path.
func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing temp file: %v", err)
	}
	return path
}

func TestDecodeCSV(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    [][]string
	}{
		{
			name:    "comma delimited",
			content: "name,email\nAlice,a@x.com\nBob,b@x.com\n",
			want:    [][]string{{"name", "email"}, {"Alice", "a@x.com"}, {"Bob", "b@x.com"}},
		},
		{
			name:    "semicolon delimited",
			content: "name;email\nAlice;a@x.com\n",
			want:    [][]string{{"name", "email"}, {"Alice", "a@x.com"}},
		},
		{
			name:    "quoted fields with embedded comma",
			content: "name,note\n\"Doe, John\",hi\n",
			want:    [][]string{{"name", "note"}, {"Doe, John", "hi"}},
		},
		{
			name:    "ragged rows allowed",
			content: "a,b,c\n1,2\n3,4,5,6\n",
			want:    [][]string{{"a", "b", "c"}, {"1", "2"}, {"3", "4", "5", "6"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTempFile(t, "data.csv", tt.content)
			got, err := decodeCSV(path)
			if err != nil {
				t.Fatalf("decodeCSV: unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("decodeCSV() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDecodeCSVMissingFile(t *testing.T) {
	if _, err := decodeCSV(filepath.Join(t.TempDir(), "nope.csv")); err == nil {
		t.Error("decodeCSV() on missing file: expected error, got nil")
	}
}
