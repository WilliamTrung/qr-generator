# QR Generator

## About

**QR Generator** is a lightweight Go CLI tool that converts any string text into a QR code image (PNG). Use it to encode URLs, contact info, addresses, or plain text into scannable QR codes for print, web, or mobile sharing.

### Features

- **Simple CLI** — One command to generate a QR code from text
- **PNG output** — Standard image format compatible with all platforms
- **Configurable size** — Choose image dimensions from 64×64 to 512×512 pixels
- **Error correction** — Medium recovery level by default for reliable scanning
- **No external services** — Runs locally, no API keys or internet required

### Use Cases

- Share URLs, Google Maps links, or Wi‑Fi credentials
- Encode contact details (vCard) or plain messages
- Generate QR codes for events, menus, or marketing materials

---

## Requirements

- **Go 1.21+** (for building from source)

---

## Installation

### Build from source

```bash
# Clone or navigate to the project
cd qr-generator

# Build the binary
go build -o qr-generator ./cmd/qr-generator

# On Windows, the output will be qr-generator.exe
go build -o qr-generator.exe ./cmd/qr-generator
```

---

## Instructions

### Basic usage

```bash
# Generate a QR code (saves to qrcode.png by default)
./qr-generator -text "https://example.com"

# Specify output file
./qr-generator -text "Hello, World!" -output hello.png

# Custom size (64–512 pixels)
./qr-generator -text "https://example.com" -size 128 -output small.png
```

### Examples

**URL**
```bash
./qr-generator -text "https://github.com" -output github-qr.png
```

**Google Maps link**
```bash
./qr-generator -text "https://www.google.com/maps?q=..." -output location.png
```

**Plain text**
```bash
./qr-generator -text "Scan for Wi-Fi password: MyNetwork123" -output wifi-info.png
```

### Command-line flags

| Flag      | Default     | Description                              |
|-----------|-------------|------------------------------------------|
| `-text`   | *(required)*| Text or URL to encode in the QR code     |
| `-output` | qrcode.png  | Output PNG file path                     |
| `-size`   | 256         | Image dimension in pixels (64–512)       |

### Help

```bash
./qr-generator -h
```

---

## Project structure

```
qr-generator/
├── cmd/qr-generator/     # CLI entrypoint
├── internal/generator/   # QR generation logic
├── go.mod
├── go.sum
└── README.md
```

---

## Development

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```
