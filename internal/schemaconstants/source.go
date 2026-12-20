// Package schemaconstants renders the Go file of constants that the module's schema copies
// declare: each condition status, condition type, reason and identifier, and the definitions
// that describe them.
package schemaconstants

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/datapointchris/gofleetresources/internal/schemacopynames"
)

// GeneratedFile is the file that Source's output is written to, at the module's root.
const GeneratedFile = "schema_constants_generated.go"

const (
	shapeFile          = schemacopynames.ResourceShape
	conditionTypesFile = schemacopynames.ResourceConditionTypes
	identifiersFile    = schemacopynames.IdentifiersSharedAcrossStores
	defsRefPrefix      = "#/$defs/"
	commentWidth       = 100
)

type conditionType struct {
	name        string
	description string
	normal      string
	kinds       []string
	reasons     []reason
}

type reason struct {
	name        string
	description string
	kinds       []string
}

type identifier struct {
	name            string
	description     string
	valueType       string
	otelAttribute   string
	warehouseColumn string
}

// Source renders the constants file from the schema copies in copies, formatted as gofmt
// formats it.
func Source(copies fs.FS) ([]byte, error) {
	version, statuses, err := readShape(copies)
	if err != nil {
		return nil, err
	}
	types, err := readConditionTypes(copies, statuses)
	if err != nil {
		return nil, err
	}
	identifiers, err := readIdentifiers(copies)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	render(&out, version, statuses, types, identifiers)
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("formatting the rendered constants: %w", err)
	}
	return formatted, nil
}

func readJSON(copies fs.FS, file string, into any) error {
	data, err := fs.ReadFile(copies, file)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("reading %s: %w", file, err)
	}
	return nil
}

// readShape reads the shape's schema_version const and the statuses a condition takes.
func readShape(copies fs.FS) (int, []string, error) {
	var shape struct {
		Properties struct {
			SchemaVersion struct {
				Const *int `json:"const"`
			} `json:"schema_version"`
		} `json:"properties"`
		Defs struct {
			Condition struct {
				Properties struct {
					Status struct {
						Enum []string `json:"enum"`
					} `json:"status"`
				} `json:"properties"`
			} `json:"condition"`
		} `json:"$defs"`
	}
	if err := readJSON(copies, shapeFile, &shape); err != nil {
		return 0, nil, err
	}
	version := shape.Properties.SchemaVersion.Const
	if version == nil {
		return 0, nil, fmt.Errorf("%s gives no integer under properties.schema_version.const", shapeFile)
	}
	statuses := shape.Defs.Condition.Properties.Status.Enum
	if len(statuses) == 0 {
		return 0, nil, fmt.Errorf("%s lists no status under $defs.condition.properties.status.enum", shapeFile)
	}
	return *version, statuses, nil
}

func readConditionTypes(copies fs.FS, statuses []string) ([]conditionType, error) {
	var schema struct {
		OneOf []struct {
			Ref string `json:"$ref"`
		} `json:"oneOf"`
		Defs map[string]struct {
			Description string   `json:"description"`
			Normal      string   `json:"x-normal"`
			Kinds       []string `json:"x-kinds"`
			Properties  struct {
				Type struct {
					Const string `json:"const"`
				} `json:"type"`
				Reason struct {
					OneOf []struct {
						Const       string   `json:"const"`
						Description string   `json:"description"`
						Kinds       []string `json:"x-kinds"`
					} `json:"oneOf"`
				} `json:"reason"`
			} `json:"properties"`
		} `json:"$defs"`
	}
	if err := readJSON(copies, conditionTypesFile, &schema); err != nil {
		return nil, err
	}
	var types []conditionType
	for _, entry := range schema.OneOf {
		key, found := strings.CutPrefix(entry.Ref, defsRefPrefix)
		definition, declared := schema.Defs[key]
		switch {
		case !found || !declared:
			return nil, fmt.Errorf("%s's oneOf names %q, which is no entry under $defs", conditionTypesFile, entry.Ref)
		case definition.Properties.Type.Const != key:
			return nil, fmt.Errorf("%s's condition type %s has type const %q", conditionTypesFile, key, definition.Properties.Type.Const)
		case !slices.Contains(statuses, definition.Normal):
			return nil, fmt.Errorf("%s's condition type %s has x-normal %q, which is no status in %s", conditionTypesFile, key, definition.Normal, shapeFile)
		case len(definition.Properties.Reason.OneOf) == 0:
			return nil, fmt.Errorf("%s's condition type %s lists no reason", conditionTypesFile, key)
		}
		reasons := make([]reason, 0, len(definition.Properties.Reason.OneOf))
		for _, r := range definition.Properties.Reason.OneOf {
			kinds := r.Kinds
			if len(kinds) == 0 {
				kinds = definition.Kinds
			}
			for _, kind := range kinds {
				if !slices.Contains(definition.Kinds, kind) {
					return nil, fmt.Errorf("%s's reason %s of %s names kind %q, which its type's x-kinds lack", conditionTypesFile, r.Const, key, kind)
				}
			}
			reasons = append(reasons, reason{name: r.Const, description: r.Description, kinds: kinds})
		}
		types = append(types, conditionType{
			name:        key,
			description: definition.Description,
			normal:      definition.Normal,
			kinds:       definition.Kinds,
			reasons:     reasons,
		})
	}
	if len(types) == 0 {
		return nil, fmt.Errorf("%s lists no condition type under oneOf", conditionTypesFile)
	}
	return types, nil
}

func readIdentifiers(copies fs.FS) ([]identifier, error) {
	var schema struct {
		Properties map[string]struct {
			Description     string `json:"description"`
			Type            string `json:"type"`
			OTelAttribute   string `json:"x-otel-attribute"`
			WarehouseColumn string `json:"x-warehouse-column"`
		} `json:"properties"`
	}
	if err := readJSON(copies, identifiersFile, &schema); err != nil {
		return nil, err
	}
	identifiers := make([]identifier, 0, len(schema.Properties))
	for name, property := range schema.Properties {
		identifiers = append(identifiers, identifier{
			name:            name,
			description:     property.Description,
			valueType:       property.Type,
			otelAttribute:   property.OTelAttribute,
			warehouseColumn: property.WarehouseColumn,
		})
	}
	if len(identifiers) == 0 {
		return nil, fmt.Errorf("%s declares no identifier under properties", identifiersFile)
	}
	slices.SortFunc(identifiers, func(a, b identifier) int { return strings.Compare(a.name, b.name) })
	return identifiers, nil
}

func render(out *bytes.Buffer, version int, statuses []string, types []conditionType, identifiers []identifier) {
	fmt.Fprintf(out, "// Code generated by go run ./internal/cmd/write-schema-constants from the schema copies. DO NOT EDIT.\n\n")
	fmt.Fprintf(out, "package gofleetresources\n\n")

	fmt.Fprintf(out, "// SchemaVersion is the version of %s that a Resource prints in, as the\n// shape's schema_version const gives it.\nconst SchemaVersion = %d\n\n", shapeFile, version)

	fmt.Fprintf(out, "// Each status that a condition takes, as %s gives a condition.\nconst (\n", shapeFile)
	for _, status := range statuses {
		fmt.Fprintf(out, "%s ConditionStatus = %s\n", statusConstant(status), strconv.Quote(status))
	}
	fmt.Fprintf(out, ")\n\n")

	fmt.Fprintf(out, "// Each condition type that %s declares, in its order.\nconst (\n", conditionTypesFile)
	for _, t := range types {
		writeComment(out, typeConstant(t.name), t.description)
		fmt.Fprintf(out, "%s ConditionType = %s\n", typeConstant(t.name), strconv.Quote(t.name))
	}
	fmt.Fprintf(out, ")\n\n")

	for _, t := range types {
		fmt.Fprintf(out, "// The reasons that the %s condition type lists, in its order.\nconst (\n", t.name)
		for _, r := range t.reasons {
			writeComment(out, reasonConstant(t.name, r.name), r.description)
			fmt.Fprintf(out, "%s ConditionReason = %s\n", reasonConstant(t.name, r.name), strconv.Quote(r.name))
		}
		fmt.Fprintf(out, ")\n\n")
	}

	fmt.Fprintf(out, "// Each identifier that %s declares, sorted by name.\nconst (\n", identifiersFile)
	for _, i := range identifiers {
		writeComment(out, identifierConstant(i.name), i.description)
		fmt.Fprintf(out, "%s Identifier = %s\n", identifierConstant(i.name), strconv.Quote(i.name))
	}
	fmt.Fprintf(out, ")\n\n")

	fmt.Fprintf(out, "var conditionTypeDefinitions = []ConditionTypeDefinition{\n")
	for _, t := range types {
		fmt.Fprintf(out, "{\nType: %s,\nDescription: %s,\nNormal: %s,\nKinds: %s,\nReasons: []ConditionReasonDefinition{\n",
			typeConstant(t.name), strconv.Quote(t.description), statusConstant(t.normal), stringSlice(t.kinds))
		for _, r := range t.reasons {
			fmt.Fprintf(out, "{Reason: %s, Description: %s, Kinds: %s},\n", reasonConstant(t.name, r.name), strconv.Quote(r.description), stringSlice(r.kinds))
		}
		fmt.Fprintf(out, "},\n},\n")
	}
	fmt.Fprintf(out, "}\n\n")

	fmt.Fprintf(out, "var identifierDefinitions = []IdentifierDefinition{\n")
	for _, i := range identifiers {
		fmt.Fprintf(out, "{\nIdentifier: %s,\nDescription: %s,\nValueType: %s,\nOTelAttribute: %s,\nWarehouseColumn: %s,\n},\n",
			identifierConstant(i.name), strconv.Quote(i.description), strconv.Quote(i.valueType),
			strconv.Quote(i.otelAttribute), strconv.Quote(i.warehouseColumn))
	}
	fmt.Fprintf(out, "}\n")
}

func statusConstant(status string) string { return "Condition" + exported(status) }

func typeConstant(name string) string { return "ConditionType" + exported(name) }

func reasonConstant(typeName, reasonName string) string {
	return exported(typeName) + "Reason" + exported(reasonName)
}

func identifierConstant(name string) string { return "Identifier" + exported(name) }

// initialisms spells each word that Go writes in capitals, or as its brand spells it.
var initialisms = map[string]string{"api": "API", "github": "GitHub", "id": "ID", "url": "URL"}

// exported turns a schema's name, such as slate-record or StillHolds, into the exported Go
// identifier that names it, such as SlateRecord or StillHolds.
func exported(name string) string {
	var built strings.Builder
	for _, word := range strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || r == '.' }) {
		if spelled, ok := initialisms[strings.ToLower(word)]; ok {
			built.WriteString(spelled)
			continue
		}
		built.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}
	return built.String()
}

func stringSlice(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, strconv.Quote(value))
	}
	return "[]string{" + strings.Join(quoted, ", ") + "}"
}

// writeComment writes the constant's description as a doc comment led by its name, wrapped at
// commentWidth.
func writeComment(out *bytes.Buffer, constant, description string) {
	line := "//"
	for _, word := range strings.Fields(constant + ": " + description) {
		if len(line)+1+len(word) > commentWidth && line != "//" {
			fmt.Fprintln(out, line)
			line = "//"
		}
		line += " " + word
	}
	fmt.Fprintln(out, line)
}
