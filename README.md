# rcompressor

A robust CLI compression tool for files and directories, supporting 9 archive formats — written in Go.

## Supported Formats

| Format  | Extensions                  | Compress | Decompress | Notes                                 |
| ------- | --------------------------- | -------- | ---------- | ------------------------------------- |
| ZIP     | `.zip`                      | yes      | yes        | Universal format, files & dirs        |
| TAR     | `.tar`                      | yes      | yes        | No compression, files & dirs          |
| TAR.GZ  | `.tar.gz`, `.tgz`           | yes      | yes        | Most common on Linux/macOS            |
| TAR.BZ2 | `.tar.bz2`, `.tbz2`, `.tbz` | yes      | yes        | Better ratio than gzip                |
| GZ      | `.gz`                       | yes      | yes        | Single file only                      |
| BZ2     | `.bz2`                      | yes      | yes        | Single file only                      |
| 7Z      | `.7z`                       | yes\*    | yes\*      | Requires `brew install p7zip`         |
| RAR     | `.rar`                      | yes\*    | yes\*      | Requires `brew install rar` / `unrar` |
| LZ4C    | `.lz4c`                     | yes      | yes        | Native custom format                  |

\* Requires the corresponding system binary. The tool prints install instructions if not found.

> **Not supported:** `.sit` / `.sitx` (proprietary StuffIt format — no Go or open-source tooling available)

## Installation

**Prerequisites:** Go 1.22+

```sh
git clone https://github.com/Akif-Ansari/rcompressor.git
cd rcompressor
go build -o rcompressor ./cmd/rcompressor
```

**Optional — install globally:**

```sh
go install ./cmd/rcompressor
export PATH="$PATH:$(go env GOPATH)/bin"
```

**For 7Z support:**

```sh
brew install p7zip        # macOS
sudo apt install p7zip-full  # Debian/Ubuntu
```

**For RAR support:**

```sh
brew install rar          # compress
brew install unrar        # decompress only
```

## Usage

```
rcompressor compress   <input> <output>         Compress file or directory
rcompressor decompress <input> <output>         Decompress archive
rcompressor stats      <archive>                Show compression stats
rcompressor formats                             List all supported formats

Flags:
  -f, --format <fmt>   Force a specific format (zip, tar, tar.gz, tar.bz2,
                       gz, bz2, 7z, rar, lz4c)

Aliases:  c=compress  d=decompress  s=stats  f=formats
```

## Examples

**Compress a single file:**

```sh
./rcompressor c myfile.txt myfile.zip
./rcompressor c myfile.txt myfile.tar.gz
./rcompressor c myfile.txt myfile.bz2
./rcompressor c myfile.txt myfile.gz
```

**Compress a directory:**

```sh
./rcompressor c myfolder/ archive.zip
./rcompressor c myfolder/ archive.tar.gz
./rcompressor c myfolder/ archive.tar.bz2
./rcompressor c myfolder/ archive.7z       # requires p7zip
./rcompressor c myfolder/ archive.rar      # requires rar
```

**Force a format (override extension detection):**

```sh
./rcompressor compress --format tar.gz myfolder/ output
./rcompressor compress -f zip myfile.txt output
```

**Decompress:**

```sh
./rcompressor d archive.zip        restored/
./rcompressor d archive.tar.gz     restored/
./rcompressor d archive.tar.bz2    restored/
./rcompressor d myfile.gz          myfile.txt
./rcompressor d myfile.bz2         myfile.txt
```

**Stats:**

```sh
./rcompressor s archive.zip
./rcompressor s archive.tar.gz
./rcompressor s archive.lz4c
```

**List all formats and their availability:**

```sh
./rcompressor formats
```

## Project Structure

```
rcompressor/
├── cmd/rcompressor/
│   └── main.go              CLI entry point (flag parsing, subcommands)
├── internal/core/
│   ├── core.go              Format interface, registry, top-level functions
│   ├── utils.go             Shared helpers (humanSize, tar/zip walkers, exec)
│   ├── zip.go               ZIP format
│   ├── tar.go               TAR format
│   ├── targz.go             TAR.GZ / .tgz format
│   ├── tarbz2.go            TAR.BZ2 / .tbz2 format
│   ├── gz.go                GZ single-file format
│   ├── bz2.go               BZ2 single-file format
│   ├── sevenzip.go          7Z format (exec wrapper)
│   ├── rar.go               RAR format (exec wrapper)
│   └── lz4c.go              LZ4C custom binary format
├── pkg/                     Exported libraries (reserved)
├── test/                    Tests (reserved)
└── go.mod
```

## How It Works

### Format Detection

The format is auto-detected from the file extension (e.g. `.tar.gz` → TAR.GZ). Multi-part extensions like `.tar.gz` take priority over single extensions like `.gz`. Use `-f`/`--format` to override.

### Compression Pipeline

- **ZIP** — Go stdlib `archive/zip` with Deflate
- **TAR** — Go stdlib `archive/tar`
- **TAR.GZ** — stdlib `archive/tar` piped through `compress/gzip`
- **TAR.BZ2** — stdlib `archive/tar` piped through `github.com/dsnet/compress/bzip2`
- **GZ / BZ2** — single-file stream compression
- **7Z / RAR** — thin wrappers around `7z` / `rar` system binaries

### Directory Handling

For formats that support archives (ZIP, TAR, TAR.GZ, TAR.BZ2, 7Z, RAR, LZ4C), directories are walked recursively and packed with their internal structure preserved. Single-file formats (GZ, BZ2) reject directory inputs with a helpful message.

### Security

Path traversal protection is applied during extraction: all archive entries are validated to stay within the destination directory before being written to disk.

## Dependencies

| Package                     | Purpose                                        |
| --------------------------- | ---------------------------------------------- |
| `github.com/dsnet/compress` | Bzip2 write support (stdlib only has a reader) |

All other formats use the Go standard library.

## License

MIT
