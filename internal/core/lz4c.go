package core

import (
	"archive/tar"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	lz4cMagic       = "LZ4C"
	lz4cVersion     = byte(1)
	lz4cFlagSingle  = byte(0x00)
	lz4cFlagArchive = byte(0x01)
	lz4cHeaderSize  = 4 + 1 + 1 + 8 + 8 // 22 bytes
)

type LZ4CFormat struct{}

func (l *LZ4CFormat) Name() string         { return "LZ4C" }
func (l *LZ4CFormat) Extensions() []string { return []string{".lz4c"} }
func (l *LZ4CFormat) CanCompress() bool    { return true }
func (l *LZ4CFormat) CanDecompress() bool  { return true }
func (l *LZ4CFormat) Description() string  { return "Custom LZ4 block format (native)" }

func (l *LZ4CFormat) Compress(inputPath, outputPath string) error {
	info, err := os.Stat(inputPath)
	if err != nil {
		return fmt.Errorf("cannot access %s: %w", inputPath, err)
	}

	var rawData []byte
	var flag byte
	var originalSize int64

	if info.IsDir() {
		flag = lz4cFlagArchive
		rawData, err = dirToTarBytes(inputPath)
		if err != nil {
			return fmt.Errorf("failed to create tar: %w", err)
		}
		originalSize = int64(len(rawData))
		fmt.Printf("Tar size: %s\n", humanSize(originalSize))
	} else {
		flag = lz4cFlagSingle
		rawData, err = os.ReadFile(inputPath)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		originalSize = int64(len(rawData))
	}

	sp := NewSpinner("Compressing")
	compressedData := lz4CompressBlock(rawData)
	compressedSize := int64(len(compressedData))
	sp.Done("Compression complete")

	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("cannot create output: %w", err)
	}
	defer out.Close()

	out.WriteString(lz4cMagic)
	out.Write([]byte{lz4cVersion, flag})
	binary.Write(out, binary.LittleEndian, originalSize)
	binary.Write(out, binary.LittleEndian, compressedSize)
	out.Write(compressedData)
	return nil
}

func (l *LZ4CFormat) Decompress(inputPath, outputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", inputPath, err)
	}
	defer f.Close()

	hdr := make([]byte, lz4cHeaderSize)
	if _, err := io.ReadFull(f, hdr); err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}
	if string(hdr[:4]) != lz4cMagic {
		return fmt.Errorf("invalid file: not a .lz4c archive")
	}
	if hdr[4] != lz4cVersion {
		return fmt.Errorf("unsupported version: %d", hdr[4])
	}
	flag := hdr[5]
	originalSize := int64(binary.LittleEndian.Uint64(hdr[6:14]))
	compressedSize := int64(binary.LittleEndian.Uint64(hdr[14:22]))

	fmt.Printf("Compressed: %s  ->  Original: %s\n", humanSize(compressedSize), humanSize(originalSize))

	compressedData := make([]byte, compressedSize)
	if _, err := io.ReadFull(f, compressedData); err != nil {
		return fmt.Errorf("failed to read data: %w", err)
	}

	sp := NewSpinner("Decompressing")
	dst := make([]byte, originalSize)
	n, err := lz4DecompressBlock(compressedData, dst)
	if err != nil {
		sp.Fail("Decompression failed")
		return fmt.Errorf("decompression failed: %w", err)
	}
	rawData := dst[:n]
	sp.Done("Decompression complete")

	if flag == lz4cFlagArchive {
		if err := os.MkdirAll(outputPath, 0755); err != nil {
			return fmt.Errorf("cannot create output dir: %w", err)
		}
		return extractTar(bytes.NewReader(rawData), outputPath)
	}
	return os.WriteFile(outputPath, rawData, 0644)
}

func (l *LZ4CFormat) Stats(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("cannot open %s: %w", path, err)
	}
	defer f.Close()

	fi, _ := f.Stat()
	hdr := make([]byte, lz4cHeaderSize)
	if _, err := io.ReadFull(f, hdr); err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}
	if string(hdr[:4]) != lz4cMagic {
		return fmt.Errorf("not a valid .lz4c file")
	}
	flag := hdr[5]
	originalSize := int64(binary.LittleEndian.Uint64(hdr[6:14]))
	compressedSize := int64(binary.LittleEndian.Uint64(hdr[14:22]))
	ratio := float64(originalSize) / float64(compressedSize)
	saving := (1 - float64(compressedSize)/float64(originalSize)) * 100

	fileType := "Single file"
	if flag == lz4cFlagArchive {
		fileType = "Directory archive"
	}
	overhead := fi.Size() - compressedSize - int64(lz4cHeaderSize)

	fmt.Printf("  Type               : %s\n", fileType)
	fmt.Printf("  Format version     : %d\n", hdr[4])
	fmt.Printf("  Original size      : %s (%d bytes)\n", humanSize(originalSize), originalSize)
	fmt.Printf("  Compressed size    : %s (%d bytes)\n", humanSize(compressedSize), compressedSize)
	fmt.Printf("  Header overhead    : %d bytes\n", lz4cHeaderSize+overhead)
	fmt.Printf("  Compression ratio  : %.4fx\n", ratio)
	fmt.Printf("  Space saved        : %.2f%%\n", saving)
	fmt.Printf("  Bits per byte      : %.2f\n", 8.0/ratio)
	fmt.Println()

	barWidth := 40
	filled := int(float64(barWidth) * float64(compressedSize) / float64(originalSize))
	if filled > barWidth {
		filled = barWidth
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	fmt.Printf("  [%s] %.1f%% of original\n", bar, 100-saving)
	return nil
}

// ─── helpers ──────────────────────────────────────────────────────────────────

// dirToTarBytes archives a directory into an in-memory tar byte slice.
func dirToTarBytes(dirPath string) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	if err := writeTar(tw, dirPath); err != nil {
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Placeholder LZ4 block compression.
// Replace CompressBlock/DecompressBlock with github.com/pierrec/lz4 for real compression.
func lz4CompressBlock(src []byte) []byte {
	out := make([]byte, len(src))
	copy(out, src)
	return out
}

func lz4DecompressBlock(src, dst []byte) (int, error) {
	n := copy(dst, src)
	return n, nil
}
