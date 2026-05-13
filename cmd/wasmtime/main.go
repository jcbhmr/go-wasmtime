package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/jcbhmr/go-crossexec"
	"github.com/ulikunitz/xz/v2"
	"go.jcbhmr.com/wasmtime/internal/assets"
	"go.jcbhmr.com/wasmtime/internal/meta"
	"go.jcbhmr.com/wasmtime/internal/platformdirs"
	"golang.org/x/mod/semver"
)

var FileName = func() string {
	if runtime.GOOS == "windows" {
		return "wasmtime.exe"
	} else {
		return "wasmtime"
	}
}()

func ExtractTarXzTo(r io.Reader, dir string, trimPrefix string) error {
	xzr, err := xz.NewReader(r)
	if err != nil {
		return err
	}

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

		p := filepath.Join(dir, strings.TrimPrefix(hdr.Name, trimPrefix))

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

func main() {
	appCacheDir, err := platformdirs.UserCacheDir("go-wasmtime", "jcbhmr", strings.TrimPrefix(semver.Build(meta.Version), "+"))
	if err != nil {
		log.Fatal(err)
	}

	err = os.MkdirAll(filepath.Dir(appCacheDir), 0o755)
	if err != nil {
		log.Fatal(err)
	}

	appCacheDirNew := fmt.Sprintf("%s.NEW-%d", appCacheDir, rand.IntN(100))

	err = os.Mkdir(appCacheDirNew, 0o755)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			// continue
		} else {
			log.Fatal(err)
		}
	} else {
		r := bytes.NewReader(assets.Wasmtime_v_version__aarch64_linux_tar_xz)
		trimPrefix := fmt.Sprintf("wasmtime-v%s-aarch64-linux/", strings.TrimPrefix(semver.Build(meta.Version), "+"))
		err := ExtractTarXzTo(r, appCacheDirNew, trimPrefix)
		if err != nil {
			err = errors.Join(err, os.RemoveAll(appCacheDirNew))
			log.Fatal(err)
		}
	}

	err = os.Rename(appCacheDirNew, appCacheDir)
	if err != nil {
		err := os.RemoveAll(appCacheDirNew)
		if err != nil {
			log.Fatal(err)
		}
		if errors.Is(err, fs.ErrExist) {
			// continue
		} else {
			log.Fatal(err)
		}
	}

	cmd := &exec.Cmd{
		Path: filepath.Join(appCacheDir, FileName),
		Args: os.Args,
	}
	log.Fatal((*crossexec.CmdExt)(cmd).CrossExec())
}
