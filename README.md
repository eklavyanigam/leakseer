# Leakseer

A command-line tool, written in Go, that scans files and folders for leaked secrets such as API keys and tokens. Its focus is AI tooling: besides generic secret formats, it checks `.env` files and MCP/AI tool configs, where keys often end up by accident.

> **Status: in progress.** This is a learning project, built one stage at a time. Not ready for real use yet.

## Design Rules
- Standard library only, no third-party dependencies.
- Findings never contain the full secret, only a masked preview.

## Progress
- [x] Project setup
- [x] Scan a single file
- [x] Recursive folder scanning
- [ ] Pluggable detectors
- [ ] Concurrent scanning
- [ ] `.env` and MCP config rules
- [ ] False-positive handling
- [ ] CLI flags, JSON output and exit codes
- [ ] Docs, tests and CI

## Usage

```
go run . <folder>
```

You can also pass a single file instead of a folder.

- Warnings (unreadable files, skipped files) are printed to stderr.
- Exit code 2 means the scan could not run (missing argument, or the folder could not be read).
