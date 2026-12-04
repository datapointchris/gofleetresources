# gofleetresources

Every fleet service prints a resource in one shape, whatever its kind: a slate record or worklog, a
fleet run, an inbox row, a GitHub pull request. This module gives a Go reader that shape as types,
the constants for each condition and shared identifier, and one parser for a resource's name.

JSON Schemas in the fleet library, `terminal-library-fleet`, define all of it. The module holds a
byte copy of each one in the table below, and generates its constants from those copies:

| File | Holds |
| --- | --- |
| `resource-shape-schema.json` | The envelope: `kind`, `name`, `metadata`, `spec`, and `status` with its conditions |
| `resource-condition-types-schema.json` | Each condition type, its normal status, the kinds that carry it, and its reasons in order |
| `identifiers-shared-across-stores-schema.json` | Each identity that more than one store joins on, with its OpenTelemetry attribute and warehouse column |
| `service-resource-collections-schema.json` | Each collection of resources that a service serves by name: its pattern, name template, route and contract |

## Install

```sh
go get github.com/datapointchris/gofleetresources
```

It needs the Go version that its `go.mod` declares, or newer. It imports nothing outside the
standard library.

## Names take the form `<service>/<collection>/<id>`, except where a vendor's collection declares its own

The id is one path segment. Each byte outside `[A-Za-z0-9._~-]` is percent-encoded, as RFC 3986
encodes a segment, so an inbox row keyed `hard-to-read-sentences/fleet-audit` is named
`fleet/inbox-rows/hard-to-read-sentences%2Ffleet-audit`. GitHub's pull requests keep
`github/<owner>/<repo>/pulls/<n>`.

```go
collections := gofleetresources.DeclaredCollections()

name, err := gofleetresources.ParseName("fleet/inbox-rows/hard-to-read-sentences%2Ffleet-audit", collections)
if err != nil {
 return err // a *NameError
}
name.Service()          // "fleet"
name.Collection().Key   // "fleet-inbox-rows"
name.ID()               // "hard-to-read-sentences/fleet-audit", decoded

rows, _ := collections.Lookup("fleet-inbox-rows")
built, err := rows.Name(map[string]string{"id": "hard-to-read-sentences/fleet-audit"})
built.String()          // "fleet/inbox-rows/hard-to-read-sentences%2Ffleet-audit"
```

`ParseName` matches the name against each collection's `pattern`, and reads its segments by the
collection's `x-name-template`. When no pattern matches, `ParseName` refuses the name with a
`*NameError`. Its message names the grammar, and each collection of the service that the name
starts with:

```text
slate/record/4048 is not a resource name. A name is <service>/<collection>/<id>, with the id
percent-encoded as one path segment. Its collections are slate/records/{id}, such as
slate/records/4048; slate/worklogs/{id}, such as slate/worklogs/4941.2.
```

A collection as a whole is named by its template less the `{id}` that ends it, such as
`slate/records`. `Collections.LookupWholeName` reads such a name. So a reader that takes a
collection or one of its resources tries it before `ParseName`. GitHub's pull requests have an
owner and a repo before the id. `Collection.WholeName` answers false for such a collection.

```go
records, ok := collections.LookupWholeName("slate/records")
records.Key             // "slate-records"
whole, _ := records.WholeName()   // "slate/records"
```

`Name.APIPath` expands the collection's `x-api-path` with the name's segments, such as
`/api/v1/runs/99764/` for `fleet/runs/99764`. It returns false for a collection with no route of
its own. `ParseCollections` reads another copy of the collections schema, such as a test's.

## A resource decodes into `Resource`, and its spec into the kind's own type

```go
var resource gofleetresources.Resource
if err := json.Unmarshal(body, &resource); err != nil {
 return err
}
var spec issueSpec
if err := json.Unmarshal(resource.Spec, &spec); err != nil {
 return err
}
for _, condition := range resource.Status.Conditions {
 definition, _ := gofleetresources.LookupConditionType(condition.Type)
 unusual := condition.Status != definition.Normal // a view colors this one
}
id, _ := resource.Metadata.Identifiers[gofleetresources.IdentifierSlateRecord].Int()
```

`Status.Extra` keeps each key that a kind adds to `status` beside `state`, `conditions` and
`children`, so a reader that writes a resource back loses none of them.

A service validates what it serves against the shape. `SchemaCopies` embeds the copies, and
`ResourceShapeSchemaFile` names the shape's.

To read a route's answer as a resource, a client names `MediaType` in `Accept`. `MediaType` is
`application/vnd.fleet.resource+json`. The service then answers with that `Content-Type`. Without
it, the route answers in its own shape.

## Each copy changes in the library first, then is copied here again

A copy is never edited here. Each copy stays byte-equal to its library file, under that file's
`$id`. Where the fleet data catalog lists this repo as a producer, its
`catalog-contracts copied-values` check fails a copy whose bytes differ. So a schema change lands
in the library first. Then copy the changed file here byte for byte, and generate the constants
again:

```sh
cp ~/.local/share/terminal-library-fleet/<file>-schema.json .
go generate ./...   # rewrites schema_constants_generated.go
go test ./...       # fails while the generated file and the copies disagree
```

## Releases

A push to `main` runs the tests on each operating system in the release workflow's matrix. Then it
tags the next version from the conventional-commit types. The module stays on 0.x until its API is settled.
