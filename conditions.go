package gofleetresources

import "slices"

// Condition is one condition that a service derives on every read, as resource-shape-schema.json
// gives a condition. resource-condition-types-schema.json lists each type and its reasons, and
// ConditionTypeDefinitions reads that list.
type Condition struct {
	Type   ConditionType   `json:"type"`
	Status ConditionStatus `json:"status"`
	Reason ConditionReason `json:"reason"`
	// Message is the reason's detail for a person, such as the records a dependency waits on.
	Message string `json:"message,omitempty"`
}

// ConditionType is what a condition reports, such as Ready.
type ConditionType string

// ConditionStatus is whether a condition holds, as Kubernetes spells a condition's status.
type ConditionStatus string

// ConditionReason is why a condition's status is what it is, one of the reasons its type lists.
type ConditionReason string

// ConditionTypeDefinition is one condition type as resource-condition-types-schema.json declares
// it.
type ConditionTypeDefinition struct {
	Type        ConditionType
	Description string
	// Normal is the status a view treats as unremarkable. A view colors a condition whose status
	// differs from it.
	Normal ConditionStatus
	// Kinds names the resource kinds that carry the condition.
	Kinds []string
	// Reasons lists the type's reasons in the schema's order. Where the type's description says
	// its reasons are an order, the first reason that holds is the condition's reason.
	Reasons []ConditionReasonDefinition
}

// ConditionReasonDefinition is one reason that a condition type lists.
type ConditionReasonDefinition struct {
	Reason      ConditionReason
	Description string
	// Kinds names the resource kinds that carry the reason: its own x-kinds, or its type's where
	// it names none.
	Kinds []string
}

// ConditionTypeDefinitions returns every condition type that the module's copy of
// resource-condition-types-schema.json declares, in its order.
func ConditionTypeDefinitions() []ConditionTypeDefinition {
	definitions := slices.Clone(conditionTypeDefinitions)
	for i := range definitions {
		definitions[i].Kinds = slices.Clone(definitions[i].Kinds)
		definitions[i].Reasons = slices.Clone(definitions[i].Reasons)
		for j := range definitions[i].Reasons {
			definitions[i].Reasons[j].Kinds = slices.Clone(definitions[i].Reasons[j].Kinds)
		}
	}
	return definitions
}

// LookupConditionType returns the definition of the condition type named conditionType, and
// false where the schema declares no such type.
func LookupConditionType(conditionType ConditionType) (ConditionTypeDefinition, bool) {
	for _, definition := range ConditionTypeDefinitions() {
		if definition.Type == conditionType {
			return definition, true
		}
	}
	return ConditionTypeDefinition{}, false
}
