package gofleetresources

import "embed"

//go:generate go run ./internal/cmd/write-schema-constants

// The file names of the schema copies that SchemaCopies holds. Each is a byte copy of the file of
// the same name in the fleet library, terminal-library-fleet, and keeps that file's $id.
const (
	ResourceShapeSchemaFile                 = "resource-shape-schema.json"
	ResourceConditionTypesSchemaFile        = "resource-condition-types-schema.json"
	IdentifiersSharedAcrossStoresSchemaFile = "identifiers-shared-across-stores-schema.json"
	ServiceResourceCollectionsSchemaFile    = "service-resource-collections-schema.json"
)

// SchemaCopies holds the module's four schema copies, by the file names above. A service's test
// validates a resource it serves against the shape copy here, and ParseCollections reads the
// collections copy.
//
//go:embed resource-shape-schema.json resource-condition-types-schema.json identifiers-shared-across-stores-schema.json service-resource-collections-schema.json
var SchemaCopies embed.FS
