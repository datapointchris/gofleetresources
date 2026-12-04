package gofleetresources

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const libraryURL = "https://github.com/datapointchris/terminal-library-fleet/"

func compileCopy(t *testing.T, file string) *jsonschema.Schema {
	t.Helper()
	data, err := SchemaCopies.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("reading %s: %v", file, err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	if err := compiler.AddResource(libraryURL+file, document); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(libraryURL + file)
	if err != nil {
		t.Fatalf("compiling %s: %v", file, err)
	}
	return schema
}

func validate(t *testing.T, schema *jsonschema.Schema, value any) {
	t.Helper()
	marshaled, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(marshaled))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(instance); err != nil {
		t.Errorf("%s does not validate: %v", marshaled, err)
	}
}

func TestAMarshaledResourceValidatesAgainstTheShapeCopy(t *testing.T) {
	created := time.Date(2026, 11, 21, 4, 51, 15, 0, time.UTC)
	resource := Resource{
		SchemaVersion: SchemaVersion,
		Kind:          "issue",
		Name:          "slate/records/4048",
		Metadata: Metadata{
			Created:   created,
			Updated:   created,
			Owners:    []string{"slate/records/4941"},
			Relations: []Relation{{Type: "DiscoveredFrom", Name: "slate/records/3937"}},
			Identifiers: map[Identifier]IdentifierValue{
				IdentifierSlateRecord: IntIdentifier(4048),
				IdentifierFlow:        StringIdentifier("15649f0a01fbfb6964ab2a27b6389a35"),
			},
		},
		Spec: json.RawMessage(`{"title":"fleet show","type":"feature"}`),
		Status: Status{
			State: "open",
			Conditions: []Condition{
				{Type: ConditionTypeReady, Status: ConditionFalse, Reason: ReadyReasonDependencyOpen, Message: "waits on 4946"},
				{Type: ConditionTypeHeld, Status: ConditionFalse, Reason: HeldReasonNoClaim},
				{Type: ConditionTypeStillHolds, Status: ConditionTrue, Reason: StillHoldsReasonHolds},
				{Type: ConditionTypeNeedsPerson, Status: ConditionFalse, Reason: NeedsPersonReasonNothingAsked},
			},
			Children: []string{"github/datapointchris/fleet/pulls/12"},
			Extra:    map[string]json.RawMessage{"queued_behind": json.RawMessage(`3`)},
		},
	}
	shape := compileCopy(t, ResourceShapeSchemaFile)
	validate(t, shape, resource)
	validate(t, shape, Resource{SchemaVersion: SchemaVersion, Kind: "run", Name: "fleet/runs/99764"})
	conditionTypes := compileCopy(t, ResourceConditionTypesSchemaFile)
	for _, condition := range resource.Status.Conditions {
		validate(t, conditionTypes, condition)
	}
}

func TestTheShapeExampleRoundTripsThroughResource(t *testing.T) {
	data, err := SchemaCopies.ReadFile(ResourceShapeSchemaFile)
	if err != nil {
		t.Fatal(err)
	}
	var shape struct {
		Examples []map[string]any `json:"examples"`
	}
	if err := json.Unmarshal(data, &shape); err != nil {
		t.Fatal(err)
	}
	example := shape.Examples[0]
	example["status"].(map[string]any)["queued_behind"] = 3.0
	written, err := json.Marshal(example)
	if err != nil {
		t.Fatal(err)
	}
	var resource Resource
	if err := json.Unmarshal(written, &resource); err != nil {
		t.Fatalf("decoding the shape's example: %v", err)
	}
	rewritten, err := json.Marshal(resource)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(rewritten, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, example) {
		t.Errorf("the shape's example came back as\n%s\nfrom\n%s", rewritten, written)
	}
}
