package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"go.jcbhmr.com/wasmtime/internal/meta"
	"golang.org/x/mod/semver"
)

var args struct {
	outputDocument string
	urlTemplate    string
}

func init() {
	flag.StringVar(&args.outputDocument, "output-document", "", "TODO")
}

func Parse() {
	flag.Parse()
	if flag.NArg() < 1 {
		log.Fatal("URL_TEMPLATE argument required")
	}
	args.urlTemplate = flag.Arg(0)
}

func main() {
	Parse()

	replacer := strings.NewReplacer(
		"%{version}", meta.Version,
		"%{version_trimmed}", strings.TrimPrefix(meta.Version, "v"),
		"%{version_build}", semver.Build(meta.Version),
		"%{version_build_trimmed}", strings.TrimPrefix(semver.Build(meta.Version), "+"),
	)
	url := replacer.Replace(args.urlTemplate)

	slog.Info("http get", "url", url)
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Fatal(fmt.Errorf("unexpected status code: %d", resp.StatusCode))
	}

	slog.Info("create file", "path", args.outputDocument)
	file, err := os.Create(args.outputDocument)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	n, err := io.Copy(file, resp.Body)
	slog.Info("copy http response to file", "n", n)
	if err != nil {
		log.Fatal(err)
	}
}
