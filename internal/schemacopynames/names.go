// Package schemacopynames holds the file name of each schema copy at the module's root. The root
// package's exported names and the constants generator both read them from here. The go:embed
// line in schema_copies.go has to spell the same names, because a directive takes no constant.
package schemacopynames

// The file name of each schema copy, named for the schema it holds.
const (
	ResourceShape                 = "resource-shape-schema.json"
	ResourceConditionTypes        = "resource-condition-types-schema.json"
	IdentifiersSharedAcrossStores = "identifiers-shared-across-stores-schema.json"
	ServiceResourceCollections    = "service-resource-collections-schema.json"
)
