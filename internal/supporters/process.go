package supporters

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/xuri/excelize/v2"
)

// MatchFiles pairs each configured provider with the first file in dir whose
// name matches the provider's regex. It returns the provider-name to path map
// and an error if any regex is invalid or any provider matches no file.
func MatchFiles(cfg *Config, dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory: %w", err)
	}

	files := make(map[string]string, len(cfg.Providers))
	for _, p := range cfg.Providers {
		re, err := regexp.Compile(p.Match)
		if err != nil {
			return nil, fmt.Errorf("provider %q: invalid match pattern %q: %w", p.Name, p.Match, err)
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if re.MatchString(e.Name()) {
				files[p.Name] = filepath.Join(dir, e.Name())
				break
			}
		}
	}

	var missing []string
	for _, p := range cfg.Providers {
		if files[p.Name] == "" {
			missing = append(missing, p.Name)
		}
	}
	if len(missing) > 0 {
		return files, fmt.Errorf("missing required files for providers: %v", missing)
	}
	return files, nil
}

// readRows returns the raw rows (header first) for a provider's file.
func readRows(p Provider, path string) ([][]string, error) {
	switch p.Format {
	case "csv":
		if err := checkExt(path, ".csv"); err != nil {
			return nil, err
		}
		return decodeCSV(path)
	case "xlsx":
		if err := checkExt(path, ".xlsx"); err != nil {
			return nil, err
		}
		f, err := excelize.OpenFile(path)
		if err != nil {
			return nil, err
		}
		defer func() {
			if cerr := f.Close(); cerr != nil {
				fmt.Println(cerr)
			}
		}()
		return f.GetRows(p.Sheet)
	default:
		return nil, fmt.Errorf("unknown format %q", p.Format)
	}
}

// ProcessProvider reads path according to the provider config and returns one
// rendered record (per the shared pattern) for every row that passes the
// provider's filter.
func ProcessProvider(p Provider, pattern, path string) ([]string, error) {
	fmt.Printf("processing %s with %s\n", p.Name, path)

	rows, err := readRows(p, path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", p.Name, err)
	}
	if len(rows) < 1 {
		return nil, fmt.Errorf("%s: no rows to parse", p.Name)
	}

	// Map each logical column to its index in the header row.
	headerIdx := map[string]int{}
	for i, h := range rows[0] {
		headerIdx[normalize(h)] = i
	}
	colIdx := map[string]int{}
	for logical := range knownColumns {
		header := p.Columns.header(logical)
		if i, ok := headerIdx[normalize(header)]; ok && header != "" {
			colIdx[logical] = i
		} else {
			colIdx[logical] = -1
		}
	}

	fmt.Printf("Parsed %s records: %d\n", p.Name, len(rows)-1)

	active := make([]string, 0, len(rows)-1)
	for r := 1; r < len(rows); r++ {
		row := rows[r]
		get := func(logical string) string {
			if i, ok := colIdx[logical]; ok && i >= 0 && i < len(row) {
				return row[i]
			}
			return ""
		}

		if p.Filter != nil {
			if !strings.EqualFold(strings.TrimSpace(get(p.Filter.Column)), p.Filter.Value) {
				continue
			}
		}

		record := render(pattern, get)
		fmt.Printf("Active %s record: %s\n", p.Name, record)
		active = append(active, record)
	}

	fmt.Printf("Active %s records: %d\n", p.Name, len(active))
	return active, nil
}
