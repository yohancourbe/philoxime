# philoxime

A small command-line tool that reads supporter exports from multiple crowdfunding
platforms (Patreon, Tipée, Ulule, …), keeps only the **active** supporters from
each, and prints the merged, de-duplicated set across all of them.

Each platform exports its members in a slightly different shape: different file
formats (CSV vs XLSX), delimiters, header names and languages. Rather than hard-code
one parser per platform, philoxime is driven entirely by [`config.json`](config.json):
add or change a provider there and no code changes are needed.

## How it works

1. Load and validate the provider config.
2. For each provider, find the matching export file in the target directory by
   regex (e.g. any filename containing `patreon`).
3. Read the file, map each provider's logical columns (`name`, `status`, …) to the
   real headers, and keep the rows that pass the provider's filter (e.g. `status == "Active patron"`).
4. Merge every provider's active names, sort and de-duplicate, and print the total.

## Install / build

Requires Go 1.24+.

```bash
# Build a binary in the repo root
go build -o philoxime ./cmd/philoxime

# …or install it onto your PATH ($GOBIN)
go install ./cmd/philoxime
```

## Usage

```bash
./philoxime                                  # uses ./config.json, scans the current directory
./philoxime -dir exports                     # scan a specific folder of exports
./philoxime -config other.json -dir exports  # custom config and directory
```

| Flag      | Default       | Description                              |
| --------- | ------------- | ---------------------------------------- |
| `-config` | `config.json` | Path to the provider config file         |
| `-dir`    | `.`           | Directory to scan for the export files   |

Run without building:

```bash
go run ./cmd/philoxime -dir exports
```

## Configuration

`config.json` holds a list of providers. Each provider tells philoxime how to find
and interpret one platform's export:

```json
{
  "providers": [
    {
      "name": "patreon",
      "match": "(?i)patreon",
      "format": "csv",
      "columns": {
        "name": "name",
        "email": "email",
        "status": "patron status"
      },
      "target": "name",
      "filter": { "column": "status", "value": "Active patron" }
    }
  ]
}
```

| Field     | Required        | Meaning                                                                                  |
| --------- | --------------- | ---------------------------------------------------------------------------------------- |
| `name`    | yes             | Provider identifier, used in output.                                                     |
| `match`   | yes             | Regex matched against filenames to locate this provider's export.                        |
| `format`  | yes             | `csv` or `xlsx`.                                                                          |
| `sheet`   | xlsx only       | Worksheet name to read.                                                                  |
| `columns` | yes             | Maps a *logical* column key to the header as it appears in the file (case-insensitive).  |
| `target`  | yes             | Which logical column holds the supporter name to collect. Must exist in `columns`.       |
| `filter`  | no              | Keep only rows where `filter.column` equals `filter.value` (case-insensitive, trimmed). Omit to keep every row. |

Notes:

- Headers and filter values are matched case-insensitively and trimmed, and a
  non-breaking space is treated as a regular space, so messy exports still line up.
- CSV delimiter (`,` vs `;`) is auto-detected, and a UTF-8 BOM is tolerated.

## Project layout

```
cmd/philoxime/        Command entry point (flag parsing, orchestration, output)
internal/supporters/  Core logic: config loading, file matching, parsing/filtering
config.json           Provider definitions
```

## Development

```bash
go test ./...   # run unit + integration tests
go vet ./...    # static checks
gofmt -l .      # formatting (no output = clean)
```

The integration tests in `internal/supporters` build fake exports in a temp
directory and run them through the real `config.json`, so they don't depend on the
private files in `tests/` (which is git-ignored).

---

Made with ❤️ by Yohan Courbe for Philoxime.
