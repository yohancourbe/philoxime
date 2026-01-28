package main

import (
	"fmt"
    "strings"
	"github.com/xuri/excelize/v2"
)

type UluleRecord struct {
	Name     string `json:"identifiant / pseudonyme"`
	Email    string `json:"e-mail"`
	Statut   string `json:"statut"`
}

func parseUluleRows(rows [][]string) ([]UluleRecord, error) {
	if len(rows) < 1 {
		return nil, fmt.Errorf("no rows to parse")
	}
	headers := rows[0]
	idx := map[string]int{}
	for i, h := range headers {
		idx[normalize(h)] = i
	}
	out := make([]UluleRecord, 0, len(rows)-1)
	for r := 1; r < len(rows); r++ {
		row := rows[r]
		get := func(h string) string {
			if i, ok := idx[normalize(h)]; ok && i < len(row) {
				return row[i]
			}
			return ""
		}
		rec := UluleRecord{
			Name:            get("identifiant / pseudonyme"),
			Email:           get("e-mail"),
			Statut:          get("statut"),
		}
		out = append(out, rec)
	}
	return out, nil
}

func processUlule(path string) ([]string, error) {
	fmt.Printf("processUlule called with %s\n", path)
	if ok, err := checkExt(path, ".xlsx"); !ok {
		return 	nil, fmt.Errorf("processUlule expects .xlsx file, got: %v", err)
	}

	f, err := excelize.OpenFile(path)
    if err != nil {
        fmt.Println(err)
        return nil, err
    }
    defer func() {
        if err := f.Close(); err != nil {
            fmt.Println(err)
        }
    }()

    rows, err := f.GetRows("Membres")
    if err != nil {
        fmt.Println(err)
        return nil, err
    }

    recs, err := parseUluleRows(rows)
	if err != nil {
		return nil, fmt.Errorf("parseUluleRows: %v", err)
	}

	fmt.Printf("Parsed Ulule records: %d\n", len(recs))

    active := make([]string, 0, len(recs))
	for _, r := range recs {
		if strings.EqualFold(strings.TrimSpace(r.Statut), "Actif") {
			fmt.Printf("Active Patreon record: %s (%s)\n", r.Name, r.Email)
			active = append(active, r.Name)
		}
	}

    fmt.Printf("Active Ulule records: %d\n", len(active))

    return active, nil
}