package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// TipeeRecord defines a subset of columns from the Tipee file header.
type TipeeRecord struct {
	Identifiant       string `json:"identifiant"`
	Pseudonyme        string `json:"pseudonyme"`
	Email             string `json:"email"`
}

func parseTipeeRows(rows [][]string) ([]TipeeRecord, error) {
	if len(rows) < 1 {
		return nil, fmt.Errorf("no rows to parse")
	}
	headers := rows[0]
	idx := map[string]int{}
	for i, h := range headers {
		idx[normalize(h)] = i
	}
	out := make([]TipeeRecord, 0, len(rows)-1)
	for r := 1; r < len(rows); r++ {
		row := rows[r]
		get := func(h string) string {
			if i, ok := idx[normalize(h)]; ok && i < len(row) {
				return row[i]
			}
			return ""
		}
		rec := TipeeRecord{
			Identifiant:       get("identifiant"),
			Pseudonyme:        get("pseudonyme"),
			Email:             get("email"),
		}
		out = append(out, rec)
	}
	return out, nil
}

func processTipee(path string) ([]string, error) {
	fmt.Printf("processTipee called with %s\n", path)
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".csv" {
		return nil, fmt.Errorf("processTipee expects .csv file, got: %s", ext)
	}

	rows, err := decodeCSV(path)
	if err != nil {
		return nil, fmt.Errorf("decodeCSV: %v", err)
	}
	recs, err := parseTipeeRows(rows)
	if err != nil {
		return nil, fmt.Errorf("parseTipeeRows: %v", err)
	}
	
	fmt.Printf("Parsed Tipee records: %d\n", len(recs))
	
	active := make([]string, 0, len(recs))
	for _, r := range recs {
		fmt.Printf("Active Tipee record: %s (%s)\n", r.Pseudonyme, r.Email)
		active = append(active, r.Pseudonyme)
	}
	fmt.Printf("Active Tipee records: %d\n", len(active))
	return active, nil
}
