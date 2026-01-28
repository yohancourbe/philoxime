package main

import (
	"fmt"
	"strings"
)

type PatreonRecord struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	PatronStatus    string `json:"patron_status"`
}

func parsePatreonRows(rows [][]string) ([]PatreonRecord, error) {
	if len(rows) < 1 {
		return nil, fmt.Errorf("no rows to parse")
	}
	headers := rows[0]
	idx := map[string]int{}
	for i, h := range headers {
		idx[normalize(h)] = i
	}
	out := make([]PatreonRecord, 0, len(rows)-1)
	for r := 1; r < len(rows); r++ {
		row := rows[r]
		get := func(h string) string {
			if i, ok := idx[normalize(h)]; ok && i < len(row) {
				return row[i]
			}
			return ""
		}
		rec := PatreonRecord{
			Name:            get("name"),
			Email:           get("email"),
			PatronStatus:    get("patron status"),
		}
		out = append(out, rec)
	}
	return out, nil
}

func processPatreon(path string) ([]string, error) {
	fmt.Printf("processPatreon called with %s\n", path)

	if ok, err := checkExt(path, ".csv"); !ok {
		return nil, fmt.Errorf("checkExt: %v", err)
	}

	rows, err := decodeCSV(path)
	if err != nil {
		return nil, fmt.Errorf("decodeCSV: %v", err)
	}

	recs, err := parsePatreonRows(rows)
	if err != nil {
		return nil, fmt.Errorf("parsePatreonRows: %v", err)
	}

	fmt.Printf("Parsed Patreon records: %d\n", len(recs))

	active := make([]string, 0, len(recs))
	for _, r := range recs {
		if strings.EqualFold(strings.TrimSpace(r.PatronStatus), "Active patron") {
			fmt.Printf("Active Patreon record: %s (%s)\n", r.Name, r.Email)
			active = append(active, r.Name)
		}
	}
	fmt.Printf("Active Patreon records: %d\n", len(active))

	return active, nil
}
