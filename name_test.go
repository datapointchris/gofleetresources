package gofleetresources

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestParseNameReadsEveryDeclaredName(t *testing.T) {
	collections := DeclaredCollections()
	for _, collection := range collections.All() {
		for _, example := range collection.Examples {
			name, err := ParseName(example, collections)
			if err != nil {
				t.Fatalf("ParseName(%q): %v", example, err)
			}
			if name.Collection().Key != collection.Key || name.String() != example {
				t.Errorf("ParseName(%q) = collection %s, written %s", example, name.Collection().Key, name.String())
			}
		}
	}

	cases := []struct {
		raw, collection, service, id, apiPath string
		segments                              map[string]string
	}{
		{raw: "slate/records/4048", collection: "slate-records", service: "slate", id: "4048", apiPath: "/api/v1/records/4048"},
		{raw: "slate/worklogs/4941.2", collection: "slate-worklogs", service: "slate", id: "4941.2", apiPath: "/api/v1/worklogs/4941.2"},
		{raw: "fleet/runs/99764", collection: "fleet-runs", service: "fleet", id: "99764", apiPath: "/api/v1/runs/99764/"},
		{
			raw: "fleet/inbox-rows/hard-to-read-sentences%2Ffleet-audit", collection: "fleet-inbox-rows", service: "fleet",
			id: "hard-to-read-sentences/fleet-audit", apiPath: "/api/v1/inbox/rows/hard-to-read-sentences%2Ffleet-audit",
		},
		{
			raw: "github/datapointchris/slate/pulls/412", collection: "github-pulls", service: "github", id: "412",
			apiPath: "/repos/datapointchris/slate/pulls/412", segments: map[string]string{"owner": "datapointchris", "repo": "slate"},
		},
	}
	for _, c := range cases {
		name, err := ParseName(c.raw, collections)
		if err != nil {
			t.Fatalf("ParseName(%q): %v", c.raw, err)
		}
		if name.Collection().Key != c.collection || name.Service() != c.service || name.ID() != c.id {
			t.Errorf("ParseName(%q) = collection %s, service %s, id %q", c.raw, name.Collection().Key, name.Service(), name.ID())
		}
		for variable, want := range c.segments {
			if got, ok := name.Segment(variable); !ok || got != want {
				t.Errorf("ParseName(%q).Segment(%q) = %q, %v; want %q", c.raw, variable, got, ok, want)
			}
		}
		if path, ok := name.APIPath(); path != c.apiPath || ok != (c.apiPath != "") {
			t.Errorf("ParseName(%q).APIPath() = %q, %v; want %q", c.raw, path, ok, c.apiPath)
		}
	}
}

func TestParseNameRefusesANameOutsideTheGrammar(t *testing.T) {
	_, err := ParseName("slate/record/4048", DeclaredCollections())
	var nameError *NameError
	if !errors.As(err, &nameError) {
		t.Fatalf("ParseName(slate/record/4048) = %v, want a *NameError", err)
	}
	var near []string
	for _, collection := range nameError.Near {
		near = append(near, collection.Key)
	}
	if nameError.Name != "slate/record/4048" || !slices.Equal(near, []string{"slate-records", "slate-worklogs"}) || len(nameError.Matched) != 0 {
		t.Errorf("ParseName(slate/record/4048) refused with name %q, near %v, matched %d", nameError.Name, near, len(nameError.Matched))
	}
	for _, value := range []string{NameGrammar, "slate/records/4048"} {
		if !strings.Contains(err.Error(), value) {
			t.Errorf("the refusal %q does not name %q", err, value)
		}
	}
}

func TestLookupWholeNameReadsEachCollectionWithOneWholeName(t *testing.T) {
	collections := DeclaredCollections()
	for raw, key := range map[string]string{
		"slate/records": "slate-records", "slate/worklogs": "slate-worklogs",
		"fleet/runs": "fleet-runs", "fleet/inbox-rows": "fleet-inbox-rows",
	} {
		collection, ok := collections.LookupWholeName(raw)
		if !ok || collection.Key != key {
			t.Errorf("LookupWholeName(%q) = %s, %v; want %s", raw, collection.Key, ok, key)
		}
	}
	for _, raw := range []string{"slate/records/4048", "slate", "github/datapointchris/slate/pulls", "slate/record"} {
		if collection, ok := collections.LookupWholeName(raw); ok {
			t.Errorf("LookupWholeName(%q) = %s, want no collection", raw, collection.Key)
		}
	}
}

func TestCollectionNameEncodesEachSegment(t *testing.T) {
	collections := DeclaredCollections()
	inboxRows, _ := collections.Lookup("fleet-inbox-rows")
	name, err := inboxRows.Name(map[string]string{"id": "hard-to-read-sentences/fleet-audit"})
	if err != nil || name.String() != "fleet/inbox-rows/hard-to-read-sentences%2Ffleet-audit" {
		t.Errorf("an inbox row's name = %q, %v", name.String(), err)
	}
	pulls, _ := collections.Lookup("github-pulls")
	name, err = pulls.Name(map[string]string{"owner": "datapointchris", "repo": "slate", "id": "412"})
	if err != nil || name.String() != "github/datapointchris/slate/pulls/412" {
		t.Errorf("a pull request's name = %q, %v", name.String(), err)
	}
	records, _ := collections.Lookup("slate-records")
	if name, err := records.Name(map[string]string{"id": "0"}); err == nil {
		t.Errorf("slate-records named record 0 as %s, which its pattern refuses", name)
	}
}
