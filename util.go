package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"path/filepath"
)

func checkExt(path string, expectedExt string) (bool, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != expectedExt {
		return false, fmt.Errorf("invalid file extension: got %s, want %s", ext, expectedExt)
	}
	return true, nil
}

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return s
}

func decodeCSV(path string) ([][]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	sample := b
	if len(sample) > 4096 {
		sample = sample[:4096]
	}
	commaCount := bytes.Count(sample, []byte{','})
	semiCount := bytes.Count(sample, []byte{';'})
	chosen := ','
	if semiCount > commaCount {
		chosen = ';'
	}

	r := csv.NewReader(strings.NewReader(string(b)))
	r.Comma = chosen
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	return rows, nil
}