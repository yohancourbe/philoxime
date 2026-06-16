package supporters

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/xuri/excelize/v2"
)

// configPath points at the real config.json shipped at the repo root, two
// directories up from this package.
const configPath = "../../config.json"

// These integration tests drive the whole pipeline the way main() does — load
// the real config.json, match each provider to a file by its regex, read and
// filter it, then merge into one deduplicated active set. The fixtures mirror
// the shape of the real exports in tests/ (Patreon comma CSV, Tipée semicolon
// CSV with a BOM, Ulule xlsx with a "Membres" sheet) but carry only fake data.

// Fake Patreon export: comma-delimited, full header, filtered on "Patron Status".
const fakePatreonCSV = "Name,Email,Discord,Patron Status,Follows You,Tier\n" +
	"Alice Active,alice@example.com,,Active patron,No,Gold\n" +
	"Frank Former,frank@example.com,,Former patron,No,Free\n" +
	"Shared Supporter,shared@example.com,,Active patron,Yes,Silver\n"

// Fake Tipée export: UTF-8 BOM, semicolon-delimited, quoted fields, no filter.
const fakeTipeeCSV = "\ufeff\"Identifiant\";\"Pseudonyme\";\"Email\";\"Montant des Tips\";\"Récurrence du Tip\"\n" +
	"\"id-1\";\"Tina Tipper\";\"tina@example.com\";\"5,00\";\"par mois\"\n" +
	"\"id-2\";\"Shared Supporter\";\"shared@example.com\";\"10,00\";\"tip unique\"\n"

// writeFakeUluleXLSX writes a fake Ulule workbook with the "Membres" sheet and
// the subset of headers the config references, filtered on "Statut" == "Actif".
func writeFakeUluleXLSX(t *testing.T, path string) {
	t.Helper()
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			t.Errorf("closing xlsx: %v", err)
		}
	}()

	const sheet = "Membres"
	if _, err := f.NewSheet(sheet); err != nil {
		t.Fatalf("creating sheet: %v", err)
	}
	f.DeleteSheet("Sheet1")

	rows := [][]any{
		{"Nom complet", "E-mail", "Langue", "Statut"},
		{"Ophelia Active", "ophelia@example.com", "fr", "Actif"},
		{"Ivan Inactive", "ivan@example.com", "en", "Annulé"},
		{"Shared Supporter", "shared@example.com", "fr", "Actif"},
	}
	for i, row := range rows {
		cell, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			t.Fatalf("cell name: %v", err)
		}
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			t.Fatalf("writing row: %v", err)
		}
	}
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("saving xlsx: %v", err)
	}
}

// buildFixtureDir populates a fresh temp directory with the three fake exports,
// named so each provider's match regex in config.json finds exactly one file.
func buildFixtureDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	write("Patreon members fake.csv", fakePatreonCSV)
	write("Tipee philoxime fake.csv", fakeTipeeCSV)
	writeFakeUluleXLSX(t, filepath.Join(dir, "Ulule export fake.xlsx"))

	return dir
}

func TestIntegrationFullPipeline(t *testing.T) {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("loading real config.json: %v", err)
	}

	dir := buildFixtureDir(t)
	files, err := MatchFiles(cfg, dir)
	if err != nil {
		t.Fatalf("matching fixture files: %v", err)
	}

	var activeSet []string
	for _, p := range cfg.Providers {
		active, err := ProcessProvider(p, cfg.Output.Pattern, files[p.Name])
		if err != nil {
			t.Fatalf("processing %s: %v", p.Name, err)
		}
		activeSet = append(activeSet, active...)
	}

	slices.Sort(activeSet)
	activeSet = slices.Compact(activeSet)

	// Expected: Patreon actives (Alice, Shared), all Tipée (Tina, Shared),
	// Ulule actives (Ophelia, Shared), deduplicated and sorted. Former/cancelled
	// supporters are filtered out; "Shared Supporter" appears in all three.
	// Each record is rendered with config.json's "#name (#email)" pattern.
	want := []string{
		"Alice Active (alice@example.com)",
		"Ophelia Active (ophelia@example.com)",
		"Shared Supporter (shared@example.com)",
		"Tina Tipper (tina@example.com)",
	}
	if !reflect.DeepEqual(activeSet, want) {
		t.Errorf("active set = %v, want %v", activeSet, want)
	}
}

// TestIntegrationPerProvider checks each provider's fixture in isolation so a
// failure points at one format rather than the merged result.
func TestIntegrationPerProvider(t *testing.T) {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("loading real config.json: %v", err)
	}
	dir := buildFixtureDir(t)
	files, err := MatchFiles(cfg, dir)
	if err != nil {
		t.Fatalf("matching fixture files: %v", err)
	}

	want := map[string][]string{
		"patreon": {"Alice Active (alice@example.com)", "Shared Supporter (shared@example.com)"},
		"tipee":   {"Tina Tipper (tina@example.com)", "Shared Supporter (shared@example.com)"},
		"ulule":   {"Ophelia Active (ophelia@example.com)", "Shared Supporter (shared@example.com)"},
	}
	for _, p := range cfg.Providers {
		t.Run(p.Name, func(t *testing.T) {
			got, err := ProcessProvider(p, cfg.Output.Pattern, files[p.Name])
			if err != nil {
				t.Fatalf("ProcessProvider: %v", err)
			}
			if !reflect.DeepEqual(got, want[p.Name]) {
				t.Errorf("%s active = %v, want %v", p.Name, got, want[p.Name])
			}
		})
	}
}
