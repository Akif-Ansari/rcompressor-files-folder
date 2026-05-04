package core

import (
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type GzFormat struct{}

func (g *GzFormat) Name() string        { return "GZ" }
func (g *GzFormat) Extensions() []string { return []string{".gz"} }
func (g *GzFormat) CanCompress() bool   { return true }
func (g *GzFormat) CanDecompress() bool { return true }
func (g *GzFormat) Description() string { return "Gzip single-file compression" }

func (g *GzFormat) Compress(inputPath, outputPath string) error {
	info, err := os.Stat(inputPath)
	if err != nil {
		return fmt.Errorf("cannot stat %s: %w", inputPath, err)
	}
	if info.IsDir() {
		return fmt.Errorf(".gz compresses a single file — use .tar.gz for directories")
	}

	in, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", inputPath, err)
	}
	defer in.Close()

	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", outputPath, err)
	}
	defer out.Close()

	gw, err := gzip.NewWriterLevel(out, gzip.BestCompression)
	if err != nil {
		return err
	}
	gw.Name = filepath.Base(inputPath)
	defer gw.Close()

	sp := NewSpinner("Compressing")
	_, err = io.Copy(gw, in)
	if err != nil {
		sp.Fail("Compression failed")
		return fmt.Errorf("gzip write failed: %w", err)
	}
	sp.Done("Compression complete")
	return nil
}

func (g *GzFormat) Decompress(inputPath, outputPath string) error {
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

	// if outputPath looks like a directory, use the stored filename
	destPath := outputPath
	if isDir(outputPath) || strings.HasSuffix(outputPath, string(os.PathSeparator)) {
		name := gr.Name
		if name == "" {
			name = strings.TrimSuffix(filepath.Base(inputPath), ".gz")
		}
		destPath = filepath.Join(outputPath, name)
		os.MkdirAll(outputPath, 0755)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", destPath, err)
	}
	defer out.Close()

	sp := NewSpinner("Decompressing")
	_, err = io.Copy(out, gr)
	if err != nil {
		sp.Fail("Decompression failed")
		return fmt.Errorf("gzip read failed: %w", err)
	}
	sp.Done("Decompression complete")
	return nil
}

func (g *GzFormat) Stats(path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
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

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}
