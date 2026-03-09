package generator

import (
	"testing"
)

func TestQRGenerator_Generate(t *testing.T) {
	gen := NewQRGenerator(LevelMedium)

	tests := []struct {
		name    string
		text    string
		size    int
		wantErr bool
	}{
		{"valid url", "https://example.com", 256, false},
		{"valid text", "Hello, World!", 128, false},
		{"empty text", "", 256, true},
		{"size too small", "test", 32, true},
		{"size too large", "test", 1024, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := gen.Generate(tt.text, tt.size)
			if (err != nil) != tt.wantErr {
				t.Errorf("Generate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(got) == 0 {
				t.Error("Generate() returned empty PNG")
			}
		})
	}
}

func TestQRGenerator_RecoveryLevels(t *testing.T) {
	levels := []ErrorRecoveryLevel{LevelLow, LevelMedium, LevelHigh, LevelHighest}
	text := "https://example.com"
	size := 128

	for _, level := range levels {
		gen := NewQRGenerator(level)
		png, err := gen.Generate(text, size)
		if err != nil {
			t.Errorf("Level %d: %v", level, err)
		}
		if len(png) == 0 {
			t.Errorf("Level %d: empty output", level)
		}
	}
}
