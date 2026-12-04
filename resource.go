package gofleetresources

import (
	"encoding/json"
	"slices"
	"time"
)

// SchemaVersion is the version of resource-shape-schema.json that a Resource prints in.
const SchemaVersion = 1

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
	// own type with json.Unmarshal.
	Spec   json.RawMessage `json:"spec"`
	Status Status          `json:"status"`
}

// Metadata is what every resource carries whatever its kind.
type Metadata struct {
	Created time.Time `json:"created,omitzero"`
	Updated time.Time `json:"updated,omitzero"`
	// Owners names the resources this one belongs to, such as an issue's initiative.
	Owners    []string   `json:"owners,omitzero"`
	Relations []Relation `json:"relations,omitzero"`
	// Identifiers holds every identity that another store joins on, keyed by its name in
	// identifiers-shared-across-stores-schema.json. The shape requires the key, so a resource
	// always carries the map, even empty.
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

var statusKeys = []string{"state", "conditions", "children"}

// statusFields is Status without its methods, so encoding/json reads its tags.
type statusFields Status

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
