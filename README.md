# Coin Smith

Youtube:https://youtu.be/DxHh5aZSeP0

Coin Smith is a Bitcoin PSBT transaction builder focused on safe coin selection and deterministic fee/change handling.

It provides:
- A CLI that reads a fixture and writes a JSON report.
- A web interface and API to run the same builder interactively.
- PSBT (BIP-174) output suitable for downstream signing workflows.

## Features

- Defensive fixture parsing.
- Greedy coin selection strategy.
- Fee target enforcement using vbytes.
- Dust-aware change creation.
- RBF + locktime handling.
- Base64 PSBT generation.

## Requirements

- Go 1.21+

## Quick Start

```bash
./setup.sh
./cli.sh fixtures/basic_change_p2wpkh.json
./web.sh
```

The report is written to `out/<fixture_name>.json`.

## CLI Usage

```bash
./cli.sh <fixture.json>
```

## Web API

- `GET /api/health`
- `POST /api/build`

## Project Layout

- `cmd/cli`: CLI entrypoint
- `cmd/web`: web server + UI
- `internal/builder`: coin selection and PSBT assembly
- `internal/types`: fixture/report types
- `fixtures/`: sample scenarios


