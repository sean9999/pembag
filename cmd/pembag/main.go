// Command pembag is a proof-of-concept CLI for inspecting and manipulating PEM files.
//
// Usage:
//
//	pembag <file.pem>           list all PEM blocks
//	pembag <file.pem> <TYPE>    filter blocks by type (e.g. CERTIFICATE, PRIVATE KEY)
package main

import (
	"fmt"
	"os"

	"github.com/sean9999/pembag"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: pembag <file.pem> [TYPE]")
		os.Exit(1)
	}

	path := os.Args[1]
	bag, err := pembag.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) >= 3 {
		bag = bag.Get(os.Args[2])
	}

	if bag.Len() == 0 {
		fmt.Fprintln(os.Stderr, "no matching PEM blocks found")
		os.Exit(1)
	}

	_, err = bag.WriteTo(os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
