// Command pembag is a proof-of-concept CLI for inspecting and manipulating PEM files.
//
// Usage:
//
//	pembag [--type=TYPE] <file.pem> [<file.pem> ...]
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/sean9999/pembag"
)

func main() {
	pemType := flag.String("type", "", "filter blocks by PEM type (e.g. CERTIFICATE, PRIVATE KEY)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pembag [--type=TYPE] <file.pem> [<file.pem> ...]")
		flag.PrintDefaults()
	}
	flag.Parse()

	files := flag.Args()
	if len(files) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	var combined pembag.Bag
	for _, path := range files {
		bag, err := pembag.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading %s: %v\n", path, err)
			os.Exit(1)
		}
		combined = append(combined, bag...)
	}

	if *pemType != "" {
		combined = combined.OfType(*pemType)
	}

	if len(combined) == 0 {
		fmt.Fprintf(os.Stderr, "no PEM blocks of type %q found\n", *pemType)
		os.Exit(1)
	}

	_, err := io.Copy(os.Stdout, combined)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
