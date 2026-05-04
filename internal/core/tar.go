package core

import (
	"archive/tar"
	"fmt"
	"os"
)

type TarFormat struct{}

func (t *TarFormat) Name() string        { return "TAR" }
func (t *TarFormat) Extensions() []string { return []string{".tar"} }
func (t *TarFormat) CanCompress() bool   { return true }
func (t *TarFormat) CanDecompress() bool { return true }
func (t *TarFormat) Description() string { return "Tape archive, no compression" }

func (t *TarFormat) Compress(inputPath, outputPath string) error {
	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", outputPath, err)
	}
	defer out.Close()

	tw := tar.NewWriter(out)
	defer tw.Close()

	sp := NewSpinner("Archiving")
	defer sp.Done("Archiving complete")

	err = writeTarWithProgress(tw, inputPath, sp)
	if err != nil {
		sp.Fail("Archiving failed")
		return fmt.Errorf("tar write failed: %w", err)
	}
	return nil
}

func (t *TarFormat) Decompress(inputPath, outputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", inputPath, err)
	}
	defer f.Close()

	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("cannot create output dir: %w", err)
	}

	sp := NewSpinner("Extracting")
	err = extractTar(f, outputPath)
	if err != nil {
		sp.Fail("Extraction failed")
		return fmt.Errorf("tar extract failed: %w", err)
	}
	sp.Done("Extraction complete")
	return nil
}
