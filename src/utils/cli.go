package utils

import (
	"os"
	"fmt"
	"flag"
)

type Args struct {
	workers    int
	depth      int
	locations  []string
}

var workers = flag.Int("workers", 1, "Number of worker goroutines")
var depth = flag.Int("depth", 1, "Maximum depth of directory traversal")

func ParseFlags() Args {
	flag.Parse()

	if flag.NArg() < 2{
		fmt.Println("Usage: program -w <workers> -d <depth> <inputFile> <outputFile>")
		os.Exit(1)

	}

	var args Args
	args.workers = *workers
	args.depth = *depth
	args.locations = flag.Args()[:]
	return args
}
