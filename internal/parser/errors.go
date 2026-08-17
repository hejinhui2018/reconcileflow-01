package parser

import "fmt"

// errUnknownFormat signals that a requested format has no parser.
func errUnknownFormat(f Format) error {
	return fmt.Errorf("parser: unknown format %q", f)
}
