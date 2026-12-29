package gofleetresources

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"time"
)

// MediaType is what a client names in Accept to have a service answer with a resource, and the
// Content-Type of that answer. A request that names another media type gets the route's own
// shape, so a client that never asks keeps reading what it always read.
const MediaType = "application/vnd.fleet.resource+json"

// Resource is one object that a fleet service serves, in the shape resource-shape-schema.json
// holds. Spec holds what the resource's author set, in its kind's own keys, and Status what its
// service derives or observes.
type Resource struct {
	SchemaVersion int    `json:"schema_version"`
	Kind          string `json:"kind"`
	// Name is the resource's name, which ParseName reads.
	Name     string   `json:"name"`
	Metadata Metadata `json:"metadata"`
	// Spec is the kind's own object, as the service wrote it. A reader decodes it into the kind's
	// own type with json.Unmarshal. The shape requires an object, so an empty Spec is written as {}.
	Spec   json.RawMessage `json:"spec"`
	Status Status          `json:"status"`
}

// resourceFields is Resource without its methods, so encoding/json reads its tags.
type resourceFields Resource

// MarshalJSON writes the resource as the shape requires it: an unset SchemaVersion as
// SchemaVersion, an empty Spec and nil identifiers as {}, and each time in UTC.
func (r Resource) MarshalJSON() ([]byte, error) {
	fields := resourceFields(r)
	if fields.SchemaVersion == 0 {
		fields.SchemaVersion = SchemaVersion
	}
	if len(fields.Spec) == 0 {
		fields.Spec = json.RawMessage("{}")
	}
	if fields.Metadata.Identifiers == nil {
		fields.Metadata.Identifiers = map[Identifier]IdentifierValue{}
	}
	fields.Metadata.Created = fields.Metadata.Created.UTC()
	fields.Metadata.Updated = fields.Metadata.Updated.UTC()
	return json.Marshal(fields)
}

// Metadata is what every resource carries whatever its kind.
type Metadata struct {
	// Created and Updated are written in UTC, whatever their location.
	Created time.Time `json:"created,omitzero"`
	Updated time.Time `json:"updated,omitzero"`
	// Owners names the resources this one belongs to, such as an issue's initiative.
	Owners    []string   `json:"owners,omitzero"`
	Relations []Relation `json:"relations,omitzero"`
	// Identifiers holds every identity that another store joins on, keyed by its name in
	// identifiers-shared-across-stores-schema.json. The shape requires the key, so Resource writes
	// a nil map as {}.
	Identifiers map[Identifier]IdentifierValue `json:"identifiers"`
}

// Relation is one other resource that a resource points at, and how.
type Relation struct {
	// Type says how the two relate, such as DiscoveredFrom.
	Type string `json:"type"`
	Name string `json:"name"`
}

// Status is what a resource's service derives or observes.
type Status struct {
	// State is the resource's lifecycle, in its service's own words, such as open or running.
	State      string      `json:"state,omitempty"`
	Conditions []Condition `json:"conditions,omitzero"`
	// Children names what the resource produced, such as a slate issue's pull requests.
	Children []string `json:"children,omitzero"`
	// Extra holds each key that the resource's kind adds beside the three above, as the service
	// wrote it. A key that names one of the three is ignored when the status is written.
	Extra map[string]json.RawMessage `json:"-"`
}

// statusFields is Status without its methods, so encoding/json reads its tags.
type statusFields Status

// statusKeys holds the keys of Status's own fields, read from their json tags, so the struct is
// their one declaration. Extra's tag is "-", so Extra has none.
var statusKeys = jsonKeys(reflect.TypeFor[statusFields]())

// jsonKeys returns the key that encoding/json writes for each field of a struct type, in field
// order. A field tagged "-" or with no tag name is left out.
func jsonKeys(structType reflect.Type) []string {
	var keys []string
	for field := range structType.Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			keys = append(keys, name)
		}
	}
	return keys
}

// MarshalJSON writes the status's three keys and each key of Extra beside them.
func (s Status) MarshalJSON() ([]byte, error) {
	body, err := json.Marshal(statusFields(s))
	if err != nil || len(s.Extra) == 0 {
		return body, err
	}
	merged := map[string]json.RawMessage{}
	if err := json.Unmarshal(body, &merged); err != nil {
		return nil, err
	}
	for key, value := range s.Extra {
		if !slices.Contains(statusKeys, key) {
			merged[key] = value
		}
	}
	return json.Marshal(merged)
}

// UnmarshalJSON reads the status's three keys, and keeps every other key in Extra.
func (s *Status) UnmarshalJSON(data []byte) error {
	var fields statusFields
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, key := range statusKeys {
		delete(all, key)
	}
	if len(all) > 0 {
		fields.Extra = all
	}
	*s = Status(fields)
	return nil
}
