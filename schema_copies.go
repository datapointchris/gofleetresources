package gofleetresources

import (
	"embed"

	"github.com/datapointchris/gofleetresources/internal/schemacopynames"
)

//go:generate go run ./internal/cmd/write-schema-constants

// The file names of the schema copies that SchemaCopies holds. Each is a byte copy of the file of
// the same name in the fleet library, terminal-library-fleet, and keeps that file's $id.
const (
	ResourceShapeSchemaFile                 = schemacopynames.ResourceShape
	ResourceConditionTypesSchemaFile        = schemacopynames.ResourceConditionTypes
	IdentifiersSharedAcrossStoresSchemaFile = schemacopynames.IdentifiersSharedAcrossStores
	ServiceResourceCollectionsSchemaFile    = schemacopynames.ServiceResourceCollections
)

// SchemaCopies holds the module's schema copies, by the file names above. A service's test
// validates a resource it serves against the shape copy here, and DeclaredCollections reads the
// collections copy.
//
//go:embed resource-shape-schema.json resource-condition-types-schema.json identifiers-shared-across-stores-schema.json service-resource-collections-schema.json
var SchemaCopies embed.FS
