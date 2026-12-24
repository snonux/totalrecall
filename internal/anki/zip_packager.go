package anki

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ZipPackager builds the final .apkg archive from a staging directory.
type ZipPackager struct{}

// NewZipPackager returns a ZipPackager.
func NewZipPackager() *ZipPackager {
	return &ZipPackager{}
}

// CreatePackage zips every file under tempDir into outputPath (Anki package layout).
//
// Closing the archive writes the zip directory and whatever is still buffered,
// which for a small deck is the entire package. A full disk may therefore only
// show up on close, so close errors are returned unless an earlier one exists.
func (*ZipPackager) CreatePackage(tempDir, outputPath string) (err error) {
	zipFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := zipFile.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("failed to close package file: %w", closeErr)
		}
	}()

	archive := zip.NewWriter(zipFile)
	defer func() {
		if closeErr := archive.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("failed to finalize zip archive: %w", closeErr)
		}
	}()

	return filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(tempDir, path)
		if err != nil {
			return err
		}

		writer, err := archive.Create(relPath)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() {
			_ = file.Close()
		}()

		_, err = io.Copy(writer, file)
		return err
	})
}
