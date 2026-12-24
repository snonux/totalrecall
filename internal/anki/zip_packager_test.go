package anki

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// devFull accepts opens but rejects every write with ENOSPC, like a full disk.
const devFull = "/dev/full"

func requireDevFull(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(devFull); err != nil {
		t.Skipf("needs %s to simulate a full disk: %v", devFull, err)
	}
}

func TestCreatePackageReportsFinalizeError(t *testing.T) {
	requireDevFull(t)

	// One tiny file keeps the whole archive buffered until it is finalized.
	staged := t.TempDir()
	if err := os.WriteFile(filepath.Join(staged, "media"), []byte("{}"), 0644); err != nil {
		t.Fatalf("Failed to stage media file: %v", err)
	}

	tests := []struct {
		name    string
		tempDir string
		want    error
	}{
		{"finalize error is returned", staged, syscall.ENOSPC},
		{"finalize error does not mask an earlier one", filepath.Join(staged, "missing"), fs.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := NewZipPackager().CreatePackage(tt.tempDir, devFull); !errors.Is(err, tt.want) {
				t.Fatalf("CreatePackage() error = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestGenerateAPKGReportsFinalizeError covers the entry point the CLI and GUI call.
func TestGenerateAPKGReportsFinalizeError(t *testing.T) {
	requireDevFull(t)

	// The export is named after the deck, the current second and the card count,
	// so point every name it can pick within the next minute at the full device.
	outputDir := t.TempDir()
	start := time.Now()
	for i := range 60 {
		stamp := start.Add(time.Duration(i) * time.Second).Format("2006-01-02-15:04:05")
		if err := os.Symlink(devFull, filepath.Join(outputDir, fmt.Sprintf("Deck-%s-0.apkg", stamp))); err != nil {
			t.Fatalf("Failed to link export target: %v", err)
		}
	}

	err := NewGenerator(nil).GenerateAPKG(filepath.Join(outputDir, "Deck.apkg"), "Deck")
	if !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("GenerateAPKG() error = %v, want %v", err, syscall.ENOSPC)
	}
}
