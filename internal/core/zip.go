package core

import (
	"archive/zip"
	"fmt"
	"os"
)

type ZipFormat struct{}

func (z *ZipFormat) Name() string        { return "ZIP" }
func (z *ZipFormat) Extensions() []string { return []string{".zip"} }
func (z *ZipFormat) CanCompress() bool   { return true }
func (z *ZipFormat) CanDecompress() bool { return true }
func (z *ZipFormat) Description() string { return "Universal archive format" }

func (z *ZipFormat) Compress(inputPath, outputPath string) error {
	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", outputPath, err)
	}
	defer out.Close()

	w := zip.NewWriter(out)
	defer w.Close()

	sp := NewSpinner("Archiving")
	defer sp.Done("Archiving complete")

	err = writeZipWithProgress(w, inputPath, sp)
	if err != nil {
		sp.Fail("Archiving failed")
		return fmt.Errorf("zip write failed: %w", err)
	}
	return nil
}

func (z *ZipFormat) Decompress(inputPath, outputPath string) error {
	r, err := zip.OpenReader(inputPath)
	if err != nil {
		return fmt.Errorf("cannot open zip: %w", err)
	}
	defer r.Close()

	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("cannot create output dir: %w", err)
	}

	sp := NewSpinner(fmt.Sprintf("Extracting %d files", len(r.File)))
	err = extractZip(&r.Reader, outputPath)
	if err != nil {
		sp.Fail("Extraction failed")
		return fmt.Errorf("zip extract failed: %w", err)
	}
	sp.Done("Extraction complete")
	return nil
}

func (z *ZipFormat) Stats(path string) error {
	r, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("cannot open zip: %w", err)
	}
	defer r.Close()

	fi, _ := os.Stat(path)
	var totalUncompressed uint64
	for _, f := range r.File {
		totalUncompressed += f.UncompressedSize64
	}
	compressedSize := fi.Size()
	ratio := float64(totalUncompressed) / float64(compressedSize)
	saving := (1.0 - float64(compressedSize)/float64(totalUncompressed)) * 100.0

	fmt.Printf("  Files   : %d\n", len(r.File))
	fmt.Printf("  Uncompressed : %s\n", humanSize(int64(totalUncompressed)))
	fmt.Printf("  Compressed   : %s\n", humanSize(compressedSize))
	fmt.Printf("  Ratio        : %.2fx  (saved %.1f%%)\n", ratio, saving)
	return nil
}
