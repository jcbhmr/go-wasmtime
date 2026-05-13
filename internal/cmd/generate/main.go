package main

import (
	"archive/tar"
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ulikunitz/xz/v2"
	"go.jcbhmr.com/wasmtime/internal/meta"
	"golang.org/x/mod/semver"
)

var WasmtimeVersionTrimmed = strings.TrimPrefix(semver.Build(meta.Version), "+")

var Targets = []string{
	"android/amd64",
	"android/arm64",
	"linux/386",
	"linux/amd64",
	"linux/arm",
	"linux/arm64",
	"linux/riscv64",
	"linux/s390x",
	"darwin/amd64",
	"darwin/arm64",
	"windows/386",
	"windows/amd64",
	"windows/arm64",
}

var WasmtimeTargets = func() map[string]string {
	goosToEnv := map[string]string{
		"android": "android",
		"linux":   "musl",
		"darwin":  "macos",
		"windows": "windows",
	}
	goarchToArch := map[string]string{
		"amd64":   "x86_64",
		"arm64":   "aarch64",
		"386":     "i686",
		"arm":     "armv7",
		"riscv64": "riscv64gc",
		"s390x":   "s390x",
	}
	m := map[string]string{}
	for _, t := range Targets {
		goos, goarch, found := strings.Cut(t, "/")
		if !found {
			panic(fmt.Sprintf("%q not found in %q", "/", t))
		}
		arch := goarchToArch[goarch]
		env := goosToEnv[goos]
		m[t] = arch + "-" + env
	}
	return m
}()

type ArchiveFormat string

const (
	ArchiveFormatTarXz ArchiveFormat = "tar.xz"
	ArchiveFormatZip   ArchiveFormat = "zip"
)

var WasmtimeArchiveFormats = func() map[string]ArchiveFormat {
	m := map[string]ArchiveFormat{}
	for _, t := range Targets {
		goos, _, found := strings.Cut(t, "/")
		if !found {
			panic(fmt.Sprintf("%q not found in %q", "/", t))
		}
		if goos == "windows" {
			m[t] = ArchiveFormatZip
		} else {
			m[t] = ArchiveFormatTarXz
		}
	}
	return m
}()

type TempDir struct {
	path string
}

func CreateTempDir(pattern string) (*TempDir, error) {
	p, err := os.MkdirTemp("", pattern)
	if err != nil {
		return nil, err
	}
	return &TempDir{path: p}, nil
}

func (t *TempDir) Path() string {
	return t.path
}

func (t *TempDir) Close() error {
	return os.RemoveAll(t.path)
}

func GetDownload(url string, path string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, out.Close())
	}()
	_, err = io.Copy(out, resp.Body)
	return err
}

func ExtractTarXz(archive string, dir string) error {
	r, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, r.Close())
	}()

	xzr, err := xz.NewReader(r)
	if err != nil {
		panic(err)
	}
	defer func() {
		err = errors.Join(err, xzr.Close())
	}()

	tarr := tar.NewReader(xzr)
	for {
		hdr, err := tarr.Next()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				return err
			}
		}

		p := filepath.Join(dir, hdr.Name)

		if hdr.FileInfo().IsDir() {
			err := os.MkdirAll(p, hdr.FileInfo().Mode())
			if err != nil {
				return err
			}
			continue
		}

		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY, hdr.FileInfo().Mode())
		if err != nil {
			return err
		}
		_, err = io.Copy(f, tarr)
		err = errors.Join(err, f.Close())
		if err != nil {
			return err
		}
	}

	return nil
}

func ExtractZip(archive string, dir string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, zr.Close())
	}()

	for _, f := range zr.File {
		p := filepath.Join(dir, f.Name)

		if f.FileInfo().IsDir() {
			err := os.MkdirAll(p, f.FileInfo().Mode())
			if err != nil {
				return err
			}
			continue
		}

		fr, err := f.Open()
		if err != nil {
			return err
		}
		defer func() {
			err = errors.Join(err, fr.Close())
		}()

		w, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY, f.FileInfo().Mode())
		if err != nil {
			return err
		}
		_, err = io.Copy(w, fr)
		err = errors.Join(err, w.Close())
		if err != nil {
			return err
		}
	}

	return nil
}

func main() {
	err := func() (err error) {
		tempDir, err := CreateTempDir("wasmtime-release-assets-")
		if err != nil {
			return err
		}
		defer func() {
			err = errors.Join(err, tempDir.Close())
		}()

		for _, t := range Targets {
			wt := WasmtimeTargets[t]
			waf := WasmtimeArchiveFormats[t]

			u, err := url.Parse(fmt.Sprintf("https://github.com/bytecodealliance/wasmtime/releases/download/v%s/wasmtime-v%[1]s-%s.%s", WasmtimeVersionTrimmed, wt, waf))
			if err != nil {
				panic(err)
			}
			fileName := path.Base(u.Path)
			if fileName == "" {
				fileName = "index.html"
			}
			archivePath := filepath.Join(tempDir.Path(), fileName)

			err = GetDownload(u.String(), archivePath)
			if err != nil {
				return err
			}

			extractedPath := archivePath + ".extracted"
			err = os.Mkdir(extractedPath, 0o755)
			if err != nil {
				return err
			}

			switch waf {
			case ArchiveFormatZip:
				err = ExtractZip(archivePath, extractedPath)
				if err != nil {
					return err
				}
			case ArchiveFormatTarXz:
				err = ExtractTarXz(archivePath, extractedPath)
				if err != nil {
					return err
				}
			default:
				panic(fmt.Sprintf("unsupported archive format: %s", waf))
			}
		}
		return nil
	}()
	if err != nil {
		log.Fatal(err)
	}
}
