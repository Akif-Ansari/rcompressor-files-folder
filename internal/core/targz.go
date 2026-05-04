package core

import (
	"archive/tar"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"os"
)

type TarGzFormat struct{}

func (t *TarGzFormat) Name() string        { return "TAR.GZ" }
func (t *TarGzFormat) Extensions() []string { return []string{".tar.gz", ".tgz"} }
func (t *TarGzFormat) CanCompress() bool   { return true }
func (t *TarGzFormat) CanDecompress() bool { return true }
func (t *TarGzFormat) Description() string { return "Gzip-compressed tar archive" }

func (t *TarGzFormat) Compress(inputPath, outputPath string) error {
	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", outputPath, err)
	}
	defer out.Close()

	gw, err := gzip.NewWriterLevel(out, gzip.BestCompression)
	if err != nil {
		return err
	}
	defer gw.Close()

	tw := tar.NewWriter(gw)
	defer tw.Close()

	sp := NewSpinner("Compressing")
	defer sp.Done("Compression complete")

	err = writeTarWithProgress(tw, inputPath, sp)
	if err != nil {
		sp.Fail("Compression failed")
		return fmt.Errorf("tar.gz write failed: %w", err)
	}
	return nil
}

func (t *TarGzFormat) Decompress(inputPath, outputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", inputPath, err)
	}
	defer f.Close()

	gr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("not a valid gzip file: %w", err)
	}
	defer gr.Close()

	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("cannot create output dir: %w", err)
	}

	sp := NewSpinner("Extracting")
	err = extractTar(gr, outputPath)
	if err != nil {
		sp.Fail("Extraction failed")
		return fmt.Errorf("tar.gz extract failed: %w", err)
	}
	sp.Done("Extraction complete")
	return nil
}

func (t *TarGzFormat) Stats(path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	// gzip ISIZE (original size mod 2^32) is stored in last 4 bytes
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Seek(-4, 2); err != nil {
		return err
	}
	var isize uint32
	if err := binary.Read(f, binary.LittleEndian, &isize); err != nil {
		return err
	}
	compressedSize := fi.Size()
	ratio := float64(isize) / float64(compressedSize)
	saving := (1.0 - float64(compressedSize)/float64(isize)) * 100.0

	fmt.Printf("  Uncompressed (approx) : %s\n", humanSize(int64(isize)))
	fmt.Printf("  Compressed            : %s\n", humanSize(compressedSize))
	if isize > 0 {
		fmt.Printf("  Ratio                 : %.2fx  (saved %.1f%%)\n", ratio, saving)
	}
	return nil
}
