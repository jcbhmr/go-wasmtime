package main

import (
	"flag"
	"log"
	"log/slog"
	"os"
)

var args struct {
	recursive bool
	force     bool
	path      string
}

func init() {
	flag.BoolVar(&args.recursive, "recursive", false, "TODO")
	flag.BoolVar(&args.force, "force", false, "TODO")
}

func Parse() {
	flag.Parse()
	if flag.NArg() < 1 {
		log.Fatal("PATH argument required")
	}
	args.path = flag.Arg(0)
}

func main() {
	Parse()

	var err error
	if args.recursive {
		slog.Info("remove all", "path", args.path)
		err = os.RemoveAll(args.path)
	} else {
		slog.Info("remove", "path", args.path)
		err = os.Remove(args.path)
	}
	if err != nil {
		if args.force {
			slog.Warn("error", "err", err)
		} else {
			log.Fatal(err)
		}
	}
}
