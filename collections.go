package gofleetresources

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Collection is one collection of resources that a service serves by name, as one $defs entry of
// service-resource-collections-schema.json declares it.
type Collection struct {
	// Key is the collection's $defs key, such as slate-records.
	Key         string
	Description string
	// Service is the service that serves the collection, such as slate or github.
	Service string
	// Kinds names the resource kinds that the collection holds.
	Kinds []string
	// Pattern is the regular expression that every name in the collection matches.
	Pattern string
	// NameTemplate names each segment of the collection's names, as an RFC 6570 template such as
	// github/{owner}/{repo}/pulls/{id}.
	NameTemplate string
	// APIPath is the route at which the service serves one resource, such as
	// /api/v1/records/{id}. It is empty where the service serves no route of its own for one.
	APIPath string
	// Contract is the catalog contract that each resource in the collection holds to.
	Contract string
	// Identifier is the identifier that the collection's id is.
	Identifier Identifier
	Examples   []string

	pattern  *regexp.Regexp
	template []templateSegment
}

// templateSegment is one segment of a name template: a literal, or the variable it names.
type templateSegment struct {
	literal  string
	variable string
}

// Collections is the set of collections that one copy of service-resource-collections-schema.json
// declares. ParseCollections and DeclaredCollections build it.
type Collections struct {
	list []Collection
}

// All returns every collection, in the order of the schema's oneOf.
func (c Collections) All() []Collection {
	all := make([]Collection, 0, len(c.list))
	for _, collection := range c.list {
		all = append(all, collection.clone())
	}
	return all
}

// Lookup returns the collection whose $defs key is key, and false where none is.
func (c Collections) Lookup(key string) (Collection, bool) {
	for _, collection := range c.list {
		if collection.Key == key {
			return collection.clone(), true
		}
	}
	return Collection{}, false
}

// LookupWholeName returns the collection whose whole name is raw, such as slate/records, and
// false where no collection's is. A reader that takes a collection or one of its resources, such
// as a follower of either, tries it before ParseName.
func (c Collections) LookupWholeName(raw string) (Collection, bool) {
	for _, collection := range c.list {
		if whole, ok := collection.WholeName(); ok && whole == raw {
			return collection.clone(), true
		}
	}
	return Collection{}, false
}

// WholeName returns the name of the collection as a whole, such as slate/records: its name
// template less the {id} segment that ends it. It returns false where another variable precedes
// the id, as in github/{owner}/{repo}/pulls/{id}, because such a collection has a whole name for
// each value of that variable rather than one.
func (c Collection) WholeName() (string, bool) {
	if len(c.template) < 2 || c.template[len(c.template)-1].variable != "id" {
		return "", false
	}
	literals := make([]string, 0, len(c.template)-1)
	for _, part := range c.template[:len(c.template)-1] {
		if part.variable != "" {
			return "", false
		}
		literals = append(literals, part.literal)
	}
	return strings.Join(literals, "/"), true
}

// clone returns the collection with its own copy of each slice, so a caller that changes one
// leaves the collections that DeclaredCollections shares untouched.
func (c Collection) clone() Collection {
	c.Kinds = slices.Clone(c.Kinds)
	c.Examples = slices.Clone(c.Examples)
	return c
}

var declaredCollections = sync.OnceValues(func() (Collections, error) {
	schema, err := SchemaCopies.ReadFile(ServiceResourceCollectionsSchemaFile)
	if err != nil {
		return Collections{}, err
	}
	return ParseCollections(schema)
})

// DeclaredCollections returns the collections in the module's copy of
// service-resource-collections-schema.json. The module's tests read that copy, so a release whose
// copy does not parse is never cut, and DeclaredCollections panics only where one was.
func DeclaredCollections() Collections {
	collections, err := declaredCollections()
	if err != nil {
		panic(fmt.Sprintf("gofleetresources: its own %s does not parse: %v", ServiceResourceCollectionsSchemaFile, err))
	}
	return collections
}

type collectionsSchema struct {
	OneOf []struct {
		Ref string `json:"$ref"`
	} `json:"oneOf"`
	Defs map[string]collectionDefinition `json:"$defs"`
}

type collectionDefinition struct {
	Description  string   `json:"description"`
	Pattern      string   `json:"pattern"`
	Examples     []string `json:"examples"`
	Service      string   `json:"x-service"`
	Kinds        []string `json:"x-kinds"`
	NameTemplate string   `json:"x-name-template"`
	APIPath      string   `json:"x-api-path"`
	Contract     string   `json:"x-contract"`
	Identifier   string   `json:"x-identifier"`
}

const defsRefPrefix = "#/$defs/"

// ParseCollections reads every collection that schema declares, in the order of its oneOf. schema
// is a copy of service-resource-collections-schema.json. It refuses a collection that lacks a
// pattern, a service or a name template, and one whose examples do not each parse by its own
// pattern and template alone.
func ParseCollections(schema []byte) (Collections, error) {
	var document collectionsSchema
	if err := json.Unmarshal(schema, &document); err != nil {
		return Collections{}, fmt.Errorf("reading the collections schema: %w", err)
	}
	if len(document.OneOf) == 0 {
		return Collections{}, errors.New("the collections schema lists no collection under oneOf")
	}
	var collections Collections
	for _, entry := range document.OneOf {
		key, found := strings.CutPrefix(entry.Ref, defsRefPrefix)
		definition, declared := document.Defs[key]
		if !found || !declared {
			return Collections{}, fmt.Errorf("the collections schema's oneOf names %q, which is no entry under $defs", entry.Ref)
		}
		collection, err := newCollection(key, definition)
		if err != nil {
			return Collections{}, fmt.Errorf("collection %s: %w", key, err)
		}
		collections.list = append(collections.list, collection)
	}
	for _, collection := range collections.list {
		for _, example := range collection.Examples {
			name, err := ParseName(example, collections)
			if err != nil {
				return Collections{}, fmt.Errorf("collection %s: its example: %w", collection.Key, err)
			}
			if name.Collection().Key != collection.Key {
				return Collections{}, fmt.Errorf("collection %s: its example %s parses as collection %s", collection.Key, example, name.Collection().Key)
			}
		}
	}
	return collections, nil
}

func newCollection(key string, definition collectionDefinition) (Collection, error) {
	switch {
	case definition.Pattern == "":
		return Collection{}, errors.New("it declares no pattern")
	case definition.Service == "":
		return Collection{}, errors.New("it declares no x-service")
	case definition.NameTemplate == "":
		return Collection{}, errors.New("it declares no x-name-template")
	}
	pattern, err := regexp.Compile(definition.Pattern)
	if err != nil {
		return Collection{}, fmt.Errorf("its pattern: %w", err)
	}
	template, err := parseTemplate(definition.NameTemplate)
	if err != nil {
		return Collection{}, err
	}
	return Collection{
		Key:          key,
		Description:  definition.Description,
		Service:      definition.Service,
		Kinds:        definition.Kinds,
		Pattern:      definition.Pattern,
		NameTemplate: definition.NameTemplate,
		APIPath:      definition.APIPath,
		Contract:     definition.Contract,
		Identifier:   Identifier(definition.Identifier),
		Examples:     definition.Examples,
		pattern:      pattern,
		template:     template,
	}, nil
}

var templateVariable = regexp.MustCompile(`^\{([a-z][a-z0-9_]*)\}$`)

// parseTemplate reads a name template whose segments are each a literal or one whole {variable},
// with {id} among them.
func parseTemplate(template string) ([]templateSegment, error) {
	var segments []templateSegment
	hasID := false
	for _, segment := range strings.Split(template, "/") {
		if match := templateVariable.FindStringSubmatch(segment); match != nil {
			segments = append(segments, templateSegment{variable: match[1]})
			hasID = hasID || match[1] == "id"
			continue
		}
		if segment == "" || strings.ContainsAny(segment, "{}") {
			return nil, fmt.Errorf("its x-name-template %s has a segment that is neither a literal nor one whole {variable}", template)
		}
		segments = append(segments, templateSegment{literal: segment})
	}
	if !hasID {
		return nil, fmt.Errorf("its x-name-template %s holds no {id}", template)
	}
	return segments, nil
}
