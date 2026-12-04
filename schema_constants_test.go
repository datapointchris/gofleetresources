package gofleetresources

import (
	"bytes"
	"os"
	"testing"

	"github.com/datapointchris/gofleetresources/internal/schemaconstants"
)

func TestGeneratedConstantsMatchTheSchemaCopies(t *testing.T) {
	want, err := schemaconstants.Source(SchemaCopies)
	if err != nil {
		t.Fatalf("rendering the constants from the schema copies: %v", err)
	}
	got, err := os.ReadFile(schemaconstants.GeneratedFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from what the schema copies generate. Run `go generate ./...` and commit the result.",
			schemaconstants.GeneratedFile)
	}
}
