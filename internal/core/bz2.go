package core

import (
	"compress/bzip2"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	dsbzip2 "github.com/dsnet/compress/bzip2"
)

type Bz2Format struct{}

func (b *Bz2Format) Name() string        { return "BZ2" }
func (b *Bz2Format) Extensions() []string { return []string{".bz2"} }
func (b *Bz2Format) CanCompress() bool   { return true }
func (b *Bz2Format) CanDecompress() bool { return true }
func (b *Bz2Format) Description() string { return "Bzip2 single-file compression" }

func (b *Bz2Format) Compress(inputPath, outputPath string) error {
	info, err := os.Stat(inputPath)
	if err != nil {
		return fmt.Errorf("cannot stat %s: %w", inputPath, err)
	}
	if info.IsDir() {
		return fmt.Errorf(".bz2 compresses a single file — use .tar.bz2 for directories")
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

	bw, err := dsbzip2.NewWriter(out, &dsbzip2.WriterConfig{Level: dsbzip2.DefaultCompression})
	if err != nil {
		return fmt.Errorf("bzip2 writer init failed: %w", err)
	}
	defer bw.Close()

	sp := NewSpinner("Compressing")
	_, err = io.Copy(bw, in)
	if err != nil {
		sp.Fail("Compression failed")
		return fmt.Errorf("bzip2 write failed: %w", err)
	}
	sp.Done("Compression complete")
	return nil
}

func (b *Bz2Format) Decompress(inputPath, outputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", inputPath, err)
	}
	defer f.Close()

	br := bzip2.NewReader(f)

	destPath := outputPath
	if isDir(outputPath) || strings.HasSuffix(outputPath, string(os.PathSeparator)) {
		name := strings.TrimSuffix(filepath.Base(inputPath), ".bz2")
		destPath = filepath.Join(outputPath, name)
		os.MkdirAll(outputPath, 0755)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("cannot create %s: %w", destPath, err)
	}
	defer out.Close()

	sp := NewSpinner("Decompressing")
	_, err = io.Copy(out, br)
	if err != nil {
		sp.Fail("Decompression failed")
		return fmt.Errorf("bzip2 read failed: %w", err)
	}
	sp.Done("Decompression complete")
	return nil
}
