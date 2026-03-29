# go-mod-tidy

A simple CLI tool that runs `go mod tidy` and optionally `go mod vendor` (if a `vendor` directory exists) in the current Go project.

## Features

- Runs `go mod tidy` to synchronize `go.mod` and `go.sum`
- Automatically runs `go mod vendor` when a `vendor/` directory is present

## Installation

```bash
go install github.com/st-1dev/go-mod-tidy@latest
```

## Usage

Run the tool from the root of your Go module:

```bash
go-mod-tidy
```

The tool will:

1. Execute `go mod tidy`
2. If a `vendor/` directory exists, execute `go mod vendor`

## Build from Source

This project uses [Mage](https://magefile.org/) as a build tool.

```bash
# Build the binary
mage build

# Format the source code
mage format
```

Or build directly with Go:

```bash
CGO_ENABLED=0 go build -ldflags="-s -w" ./...
```

## Requirements

- Go 1.26+

## License

[MIT](LICENSE)
