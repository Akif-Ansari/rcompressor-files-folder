package core

import (
	"archive/tar"
	"compress/bzip2"
	"fmt"
	"os"

	dsbzip2 "github.com/dsnet/compress/bzip2"
)

type TarBz2Format struct{}

func (t *TarBz2Format) Name() string        { return "TAR.BZ2" }
func (t *TarBz2Format) Extensions() []string { return []string{".tar.bz2", ".tbz2", ".tbz"} }
func (t *TarBz2Format) CanCompress() bool   { return true }
func (t *TarBz2Format) CanDecompress() bool { return true }
func (t *TarBz2Format) Description() string { return "Bzip2-compressed tar archive" }

func (t *TarBz2Format) Compress(inputPath, outputPath string) error {
	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", outputPath, err)
	}
	defer out.Close()

	bw, err := dsbzip2.NewWriter(out, &dsbzip2.WriterConfig{Level: dsbzip2.DefaultCompression})
	if err != nil {
		return fmt.Errorf("bzip2 writer init failed: %w", err)
	}
	defer bw.Close()

	tw := tar.NewWriter(bw)
	defer tw.Close()

	sp := NewSpinner("Compressing")
	defer sp.Done("Compression complete")

	err = writeTarWithProgress(tw, inputPath, sp)
	if err != nil {
		sp.Fail("Compression failed")
		return fmt.Errorf("tar.bz2 write failed: %w", err)
	}
	return nil
}

func (t *TarBz2Format) Decompress(inputPath, outputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", inputPath, err)
	}
	defer f.Close()

	br := bzip2.NewReader(f) // stdlib reader is fine for decompression

	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("cannot create output dir: %w", err)
	}

	sp := NewSpinner("Extracting")
	err = extractTar(br, outputPath)
	if err != nil {
		sp.Fail("Extraction failed")
		return fmt.Errorf("tar.bz2 extract failed: %w", err)
	}
	sp.Done("Extraction complete")
	return nil
}
