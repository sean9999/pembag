// Command pembag is a proof-of-concept CLI for inspecting and manipulating PEM files.
//
// Usage:
//
//	pembag <file.pem>           list all PEM blocks
//	pembag <file.pem> <TYPE>    filter blocks by type (e.g. CERTIFICATE, PRIVATE KEY)
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/sean9999/pembag"
)

const usage = `
	pembag <file.pem>           list all PEM blocks
	pembag <file.pem> <TYPE>    filter blocks by type (e.g. CERTIFICATE, PRIVATE KEY)
`

func parseArgs(args []string) (string, string, error) {
	var pemFile, pemType string
	if len(args) < 2 {
		return pemFile, pemType, errors.New("too few args")
	}
	pemFile = args[1]
	if len(args) >= 3 {
		pemType = args[2]
	}
	return pemFile, pemType, nil
}

func main() {

	pemFile, pemType, err := parseArgs(os.Args)

	if err != nil {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	bag, err := pembag.ReadFile(pemFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if pemType != "" {
		bag = bag.OfType(pemType)
	}

	if len(bag) == 0 {
		fmt.Fprintf(os.Stderr, "no PEM blocks of type %q found\n", pemType)
		os.Exit(1)
	}

	_, err = io.Copy(os.Stdout, bag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
