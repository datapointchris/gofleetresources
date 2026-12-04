// Command write-schema-constants writes schema_constants_generated.go from the schema copies in
// the current directory. `go generate ./...` runs it at the module's root.
package main

import (
	"fmt"
	"os"

	"github.com/datapointchris/gofleetresources/internal/schemaconstants"
)

func main() {
	source, err := schemaconstants.Source(os.DirFS("."))
	if err != nil {
		fmt.Fprintln(os.Stderr, "write-schema-constants:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(schemaconstants.GeneratedFile, source, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write-schema-constants:", err)
		os.Exit(1)
	}
}
