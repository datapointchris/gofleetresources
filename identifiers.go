package gofleetresources

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
)

// Identifier is the name of an identity that more than one store carries, such as slate-record or
// flow, as identifiers-shared-across-stores-schema.json names it.
type Identifier string

// IdentifierDefinition is one identifier as identifiers-shared-across-stores-schema.json declares
// it.
type IdentifierDefinition struct {
	Identifier  Identifier
	Description string
	// ValueType is the JSON type of the identifier's value, string or integer.
	ValueType string
	// OTelAttribute is the attribute that an OpenTelemetry span, log or event carries the
	// identifier under. It is empty for a trace, which OpenTelemetry carries in its own trace id.
	OTelAttribute string
	// WarehouseColumn is the column that a warehouse table names the identifier.
	WarehouseColumn string
}

// IdentifierDefinitions returns every identifier that the module's copy of
// identifiers-shared-across-stores-schema.json declares, sorted by name.
func IdentifierDefinitions() []IdentifierDefinition {
	return slices.Clone(identifierDefinitions)
}

// LookupIdentifier returns the definition of identifier, and false where the schema declares no
// such identifier.
func LookupIdentifier(identifier Identifier) (IdentifierDefinition, bool) {
	for _, definition := range identifierDefinitions {
		if definition.Identifier == identifier {
			return definition, true
		}
	}
	return IdentifierDefinition{}, false
}

// IdentifierValue is one identifier's value, as the JSON wrote it: an integer for a JSON integer,
// and a string for a JSON string. It does not check the value against the type that
// identifiers-shared-across-stores-schema.json gives the identifier. IdentifierDefinition's
// ValueType holds that type.
type IdentifierValue struct {
	text    string
	number  int64
	integer bool
}

// StringIdentifier returns an identifier value holding text.
func StringIdentifier(text string) IdentifierValue {
	return IdentifierValue{text: text}
}

// IntIdentifier returns an identifier value holding number.
func IntIdentifier(number int64) IdentifierValue {
	return IdentifierValue{number: number, integer: true}
}

// Int returns the value's integer, and false where the value is a string.
func (v IdentifierValue) Int() (int64, bool) {
	return v.number, v.integer
}

// String returns the value as text: a string as it is, and an integer in decimal.
func (v IdentifierValue) String() string {
	if v.integer {
		return strconv.FormatInt(v.number, 10)
	}
	return v.text
}

// MarshalJSON writes the value as a JSON integer or string.
func (v IdentifierValue) MarshalJSON() ([]byte, error) {
	if v.integer {
		return strconv.AppendInt(nil, v.number, 10), nil
	}
	return json.Marshal(v.text)
}

// UnmarshalJSON reads a JSON string or integer, and refuses any other value.
func (v *IdentifierValue) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(data, []byte(`"`)) {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		*v = StringIdentifier(text)
		return nil
	}
	number, err := strconv.ParseInt(string(data), 10, 64)
	if err != nil {
		return fmt.Errorf("an identifier's value is a string or an integer, not %s", data)
	}
	*v = IntIdentifier(number)
	return nil
}
