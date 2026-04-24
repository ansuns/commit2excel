# commit2excel

[![Release](https://img.shields.io/github/v/release/ansuns/commit2excel?display_name=tag)](https://github.com/ansuns/commit2excel/releases/latest)
[![Issues](https://img.shields.io/github/issues/ansuns/commit2excel)](https://github.com/ansuns/commit2excel/issues)
[![Stars](https://img.shields.io/github/stars/ansuns/commit2excel?style=social)](https://github.com/ansuns/commit2excel/stargazers)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/github/license/ansuns/commit2excel)](https://github.com/ansuns/commit2excel)

[中文 README](./README.md)

`commit2excel` is a Go CLI tool that reads commit history from multiple Git/SVN repositories and exports Excel reports (raw records + per-person summary + per-repo summary).

## Highlights

- Collects data from mixed Git and SVN repositories in one run
- Supports `yesterday`, `today`, `all`, and `custom` date ranges
- Filters by author emails and names (OR within each list, AND across dimensions when both are set)
- Supports cron scheduling with optional `run_on_start`
- Exports `.xlsx` files with auto-created output directories
- Embeds timezone database (`time/tzdata`) for more reliable IANA timezone loading on Windows

## Typical Use Cases

- Daily commit reporting across many repositories
- Unified reporting for teams maintaining both Git and SVN projects
- Quick activity summaries by person and repository

## Requirements

- Go `1.22+` (only needed when building from source)
- `git` available in `PATH`
- `svn` available in `PATH` (only if SVN data is needed)

## Installation

### Option 1: Download from Releases

- Open [Releases](https://github.com/ansuns/commit2excel/releases) and download your platform package
- Unzip, place `config.yaml`, then run `commit2excel run` or `commit2excel schedule`

### Option 2: Build from Source

macOS / Linux:

```bash
go build -o ./dist/build/macos-linux/commit2excel ./cmd/exporter
```

Windows PowerShell:

```powershell
New-Item -ItemType Directory -Force .\dist\build\windows | Out-Null
go build -o .\dist\build\windows\commit2excel.exe .\cmd\exporter
```

## Quick Start (30 Seconds)

1) Copy the example config

macOS / Linux:

```bash
cp ./configs/config.example.yaml ./config.yaml
```

Windows PowerShell:

```powershell
Copy-Item .\configs\config.example.yaml .\config.yaml -Force
```

2) Update `repositories[*].path` and `export.output_dir` in `config.yaml`

3) Run one export

```bash
./commit2excel run -c ./config.yaml
```

Windows PowerShell:

```powershell
.\commit2excel.exe run -c .\config.yaml
```

4) Check output files, for example `commit_export_20260423_090001.xlsx`

> Note: if records become zero after filtering, the tool prints `no records to export` and does not create an Excel file.

## Commands and Flags

### `run`: export once

```bash
commit2excel run [flags]
```

Common flags:

- `-c, --config`: config file path (default: `config.yaml`)
- `--date-range`: override date range (`yesterday|today|all|custom`)
- `--start`: custom start date (`YYYY-MM-DD`, for `custom`)
- `--end`: custom end date (`YYYY-MM-DD`, for `custom`)
- `--emails`: override email filter (comma-separated)
- `--names`: override name filter (comma-separated)
- `--output-dir`: override output directory

Examples:

```bash
commit2excel run -c ./config.yaml --date-range yesterday
commit2excel run -c ./config.yaml --date-range custom --start 2026-04-01 --end 2026-04-23
commit2excel run -c ./config.yaml --emails "alice@example.com,bob@example.com" --names "Alice,Bob"
```

### `schedule`: start cron scheduler

```bash
commit2excel schedule -c ./config.yaml
```

Notes:

- `scheduler.enabled: true` is required, otherwise `schedule` exits with error
- `scheduler.run_on_start: true` runs one export immediately before regular cron scheduling

## Configuration

Default config path: `config.yaml` at project root (override with `-c`).

### `export`

- `output_dir`: output directory (required, auto-created if missing)
- `date_range`: `yesterday|today|all|custom`, default `yesterday`
- `custom_start` / `custom_end`: effective only for `custom`, format `YYYY-MM-DD`

Date range semantics:

- `yesterday`: yesterday `00:00:00` to `23:59:59`
- `today`: today `00:00:00` to current execution time (not end-of-day)
- `all`: no date limit
- `custom`: full-day range from `custom_start` to `custom_end`

### `filter`

- `author_emails`: email filter list, case-insensitive match
- `author_names`: name filter list, case-insensitive match

Logic:

- OR within each list
- AND across dimensions when both lists are non-empty
- Empty list means “not applied”

### `scheduler`

- `enabled`: enable scheduler
- `cron`: standard 5-field cron expression, default `0 9 * * *`
- `timezone`: IANA timezone (e.g. `Asia/Shanghai`), default `Local`
- `run_on_start`: run once immediately on startup

### `repositories`

- `name`: display name (required)
- `type`: `git` or `svn` (required, lowercase recommended)
- `path`: local path or SVN URL (required)
- `branch`: Git only; empty means using current repository `HEAD` history
- `update_before_read`: when `true`, sync before reading (Git: `git pull`, SVN: `svn update`); if sync fails, a warning is logged and local history is still used
- `enabled`: skip repository when set to `false`

## Output Details

- Export file naming: `commit_export_YYYYMMDD_hhmmss.xlsx`
- Generated sheets:
  - `原始数据`
  - `按人员汇总`
  - `按仓库汇总`
- Repository summary is printed to terminal with success/failure status per repository
- Export still proceeds if some repositories fail, as long as records remain

## Known Behaviors

- SVN logs usually do not include email; if `author_emails` is non-empty, SVN records are typically filtered out
- Git `FilesChanged` is currently not calculated, so exported value is usually `0`
- `repositories[*].branch` is the collection input value, not guaranteed to represent true branch ownership per commit
- When `repositories[*].update_before_read` is enabled, `git pull` / `svn update` failures only emit warnings and do not stop the export

## FAQ

### 1) `config: ...` errors

Check:

- config file path
- YAML indentation and field names
- required fields: `export.output_dir`, `repositories[*].name/type/path`

### 2) Why does `schedule` fail immediately?

Make sure your config has:

```yaml
scheduler:
  enabled: true
```

### 3) Why are results different when running twice on the same day?

`today` ends at the current execution time, so results naturally change as time moves forward.

### 4) Why was no Excel file generated?

Common reasons:

- all repositories failed
- filters removed all records (0 records means no Excel file is created)

### 5) `git` / `svn` command not found

Install the required tool and ensure it is available in system `PATH`.

### 6) What happens if `update_before_read` sync fails?

The tool logs a warning and continues exporting with existing local history. It does not abort the whole run.

## Development and Packaging (Optional)

Cross-compile in PowerShell:

```powershell
$env:CGO_ENABLED='0'

$env:GOOS='darwin';  $env:GOARCH='amd64'
go build -o .\dist\build\macos\commit2excel .\cmd\exporter

$env:GOOS='darwin';  $env:GOARCH='arm64'
go build -o .\dist\build\macos-arm64\commit2excel .\cmd\exporter

$env:GOOS='windows'; $env:GOARCH='amd64'
go build -o .\dist\build\windows\commit2excel.exe .\cmd\exporter
```

## Contributing

Feedback and improvement ideas are welcome via [Issues](https://github.com/ansuns/commit2excel/issues).

## License

This project is licensed under the [MIT License](./LICENSE).
