package core

import (
	"archive/tar"
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ─── human-readable size ──────────────────────────────────────────────────────

func humanSize(b int64) string {
	if b < 0 {
		return "unknown"
	}
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// ─── exec helper ─────────────────────────────────────────────────────────────

// runCmd runs a command, streaming its output to stdout/stderr.
// Returns a clear error if the binary is not found.
func runCmd(name string, args ...string) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf(
			"binary %q not found — install it first\n"+
				"  macOS : brew install %s\n"+
				"  Linux : sudo apt install %s  (or equivalent)",
			name, name, name,
		)
	}
	cmd := exec.Command(path, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// cmdAvailable returns true if the named binary is on PATH.
func cmdAvailable(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// ─── TAR walk helpers ─────────────────────────────────────────────────────────

// writeTar walks inputPath (file or directory) and writes a tar archive to w.
func writeTar(w *tar.Writer, inputPath string) error {
	info, err := os.Stat(inputPath)
	if err != nil {
		return err
	}
	base := filepath.Base(inputPath)
	if info.IsDir() {
		return filepath.Walk(inputPath, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(filepath.Dir(inputPath), path)
			if err != nil {
				return err
			}
			return tarEntry(w, path, rel, fi)
		})
	}
	return tarEntry(w, inputPath, base, info)
}

func tarEntry(w *tar.Writer, absPath, relPath string, fi os.FileInfo) error {
	// Handle symlinks by reading the link target
	var linkTarget string
	if fi.Mode()&os.ModeSymlink != 0 {
		var err error
		linkTarget, err = os.Readlink(absPath)
		if err != nil {
			return fmt.Errorf("cannot read symlink %s: %w", absPath, err)
		}
	}

	hdr, err := tar.FileInfoHeader(fi, linkTarget)
	if err != nil {
		return err
	}
	hdr.Name = relPath
	if fi.IsDir() {
		hdr.Name += "/"
		return w.WriteHeader(hdr)
	}
	
	// Skip symlinks and special files in write phase
	if fi.Mode()&os.ModeSymlink != 0 {
		return w.WriteHeader(hdr)
	}
	
	// Skip other special files
	if !fi.Mode().IsRegular() {
		return w.WriteHeader(hdr)
	}

	if err := w.WriteHeader(hdr); err != nil {
		return err
	}
	f, err := os.Open(absPath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

// writeTarWithProgress walks inputPath and writes a tar archive to w, updating progress.
func writeTarWithProgress(w *tar.Writer, inputPath string, sp *Spinner) error {
	info, err := os.Stat(inputPath)
	if err != nil {
		return err
	}

	// First pass: count files and total size
	var fileCount int64
	var totalSize int64
	err = filepath.Walk(inputPath, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors, continue walking
		}
		if !fi.IsDir() {
			fileCount++
			totalSize += fi.Size()
		}
		return nil
	})

	base := filepath.Base(inputPath)
	sp.UpdateProgress(0, totalSize, 0, fileCount)

	// Second pass: write tar
	var bytesWritten int64
	var filesWritten int64

	if info.IsDir() {
		err = filepath.Walk(inputPath, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(filepath.Dir(inputPath), path)
			if err != nil {
				return err
			}
			if !fi.IsDir() {
				filesWritten++
			}
			err = tarEntry(w, path, rel, fi)
			if err != nil {
				return err
			}
			if !fi.IsDir() {
				bytesWritten += fi.Size()
				sp.UpdateProgress(bytesWritten, totalSize, filesWritten, fileCount)
			}
			return nil
		})
	} else {
		filesWritten = 1
		bytesWritten = info.Size()
		err = tarEntry(w, inputPath, base, info)
		sp.UpdateProgress(bytesWritten, totalSize, filesWritten, fileCount)
	}
	return err
}

// extractTar reads a tar stream from r and extracts it under destDir.
func extractTar(r io.Reader, destDir string) error {
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		target := filepath.Join(destDir, filepath.Clean("/"+hdr.Name))
		// path traversal guard
		if !strings.HasPrefix(target+string(os.PathSeparator), filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe path in archive: %s", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(hdr.Mode)|0700); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode)|0600)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			f.Close()
		}
	}
	return nil
}

// ─── ZIP walk helpers ─────────────────────────────────────────────────────────

// writeZip walks inputPath (file or directory) and writes a zip archive to w.
func writeZip(w *zip.Writer, inputPath string) error {
	info, err := os.Stat(inputPath)
	if err != nil {
		return err
	}
	base := filepath.Base(inputPath)
	if info.IsDir() {
		return filepath.Walk(inputPath, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(filepath.Dir(inputPath), path)
			if err != nil {
				return err
			}
			return zipEntry(w, path, rel, fi)
		})
	}
	return zipEntry(w, inputPath, base, info)
}

func zipEntry(w *zip.Writer, absPath, relPath string, fi os.FileInfo) error {
	if fi.IsDir() {
		_, err := w.Create(relPath + "/")
		return err
	}
	fh, err := zip.FileInfoHeader(fi)
	if err != nil {
		return err
	}
	fh.Name = relPath
	fh.Method = zip.Deflate
	zw, err := w.CreateHeader(fh)
	if err != nil {
		return err
	}
	f, err := os.Open(absPath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(zw, f)
	return err
}

// writeZipWithProgress walks inputPath and writes a zip archive to w, updating progress.
func writeZipWithProgress(w *zip.Writer, inputPath string, sp *Spinner) error {
	info, err := os.Stat(inputPath)
	if err != nil {
		return err
	}

	// First pass: count files and total size
	var fileCount int64
	var totalSize int64
	err = filepath.Walk(inputPath, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors, continue walking
		}
		if !fi.IsDir() {
			fileCount++
			totalSize += fi.Size()
		}
		return nil
	})

	base := filepath.Base(inputPath)
	sp.UpdateProgress(0, totalSize, 0, fileCount)

	// Second pass: write zip
	var bytesWritten int64
	var filesWritten int64

	if info.IsDir() {
		err = filepath.Walk(inputPath, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(filepath.Dir(inputPath), path)
			if err != nil {
				return err
			}
			if !fi.IsDir() {
				filesWritten++
			}
			err = zipEntry(w, path, rel, fi)
			if err != nil {
				return err
			}
			if !fi.IsDir() {
				bytesWritten += fi.Size()
				sp.UpdateProgress(bytesWritten, totalSize, filesWritten, fileCount)
			}
			return nil
		})
	} else {
		filesWritten = 1
		bytesWritten = info.Size()
		err = zipEntry(w, inputPath, base, info)
		sp.UpdateProgress(bytesWritten, totalSize, filesWritten, fileCount)
	}
	return err
}

// extractZip extracts a zip archive to destDir.
func extractZip(r *zip.Reader, destDir string) error {
	for _, f := range r.File {
		target := filepath.Join(destDir, filepath.Clean("/"+f.Name))
		if !strings.HasPrefix(target+string(os.PathSeparator), filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe path in archive: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(target, f.Mode()|0700)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode()|0600)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
