package generator

import (
	"fmt"

	"github.com/skip2/go-qrcode"
)

// ErrorRecoveryLevel represents QR code error correction level.
type ErrorRecoveryLevel int

const (
	// LevelLow allows ~7% damage recovery.
	LevelLow ErrorRecoveryLevel = iota
	// LevelMedium allows ~15% damage recovery.
	LevelMedium
	// LevelHigh allows ~30% damage recovery.
	LevelHigh
	// LevelHighest allows ~30% damage recovery (maximum redundancy).
	LevelHighest
)

// Generator generates QR codes as PNG images from text.
type Generator interface {
	// Generate produces a PNG-encoded QR code from the given text.
	// size is the image dimension in pixels (e.g., 256 for 256x256).
	Generate(text string, size int) ([]byte, error)
}

// QRGenerator implements Generator using go-qrcode.
type QRGenerator struct {
	recoveryLevel ErrorRecoveryLevel
}

// NewQRGenerator returns a new QRGenerator with the given error recovery level.
func NewQRGenerator(level ErrorRecoveryLevel) *QRGenerator {
	return &QRGenerator{recoveryLevel: level}
}

// Generate produces a PNG-encoded QR code from the given text.
func (g *QRGenerator) Generate(text string, size int) ([]byte, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}
	if size < 64 || size > 512 {
		return nil, fmt.Errorf("size must be between 64 and 512, got %d", size)
	}

	level := g.toQRCodeLevel()
	png, err := qrcode.Encode(text, level, size)
	if err != nil {
		return nil, fmt.Errorf("encode QR code: %w", err)
	}
	return png, nil
}

func (g *QRGenerator) toQRCodeLevel() qrcode.RecoveryLevel {
	switch g.recoveryLevel {
	case LevelLow:
		return qrcode.Low
	case LevelMedium:
		return qrcode.Medium
	case LevelHigh:
		return qrcode.High
	case LevelHighest:
		return qrcode.Highest
	default:
		return qrcode.Medium
	}
}
