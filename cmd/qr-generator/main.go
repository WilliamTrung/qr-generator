// Package main provides the CLI entrypoint for the QR code generator.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/qr-generator/qr-generator/internal/generator"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	text := flag.String("text", "", "Text or URL to encode in the QR code (required)")
	output := flag.String("output", "qrcode.png", "Output PNG file path")
	size := flag.Int("size", 256, "Image size in pixels (64-512)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s -text <string> [options]\n\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if *text == "" {
		flag.Usage()
		return fmt.Errorf("text is required")
	}

	gen := generator.NewQRGenerator(generator.LevelMedium)
	png, err := gen.Generate(*text, *size)
	if err != nil {
		return fmt.Errorf("generate QR code: %w", err)
	}

	if err := os.WriteFile(*output, png, 0644); err != nil {
		return fmt.Errorf("write file %s: %w", *output, err)
	}

	abs, _ := filepath.Abs(*output)
	fmt.Printf("QR code saved to %s\n", abs)
	return nil
}
