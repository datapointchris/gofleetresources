# gofleetresources — Claude Code instructions

A public Go library of the fleet's resource shape, for every Go reader of fleet resources,
released as git tags. The `rg` under § Releasing lists the readers that import it. Its tier is
`fleet`, so it names the fleet's services and collections freely. `README.md` is what a consumer reads, and the godoc is the rest of the product.

## Layout

| Path | Holds |
| --- | --- |
| `*-schema.json` | Byte copies of the fleet library's schemas that the module embeds, each under the library's `$id` |
| `schema_copies.go` | `SchemaCopies`, the embedded copies, their file names, and the `go:generate` line |
| `schema_constants_generated.go` | `SchemaVersion`, each condition status, condition type, reason and identifier as a constant, and their definitions |
| `resource.go` | `Resource`, `Metadata`, `Relation`, `Status` and `MediaType`. `Status.Extra` keeps a kind's own status keys |
| `conditions.go` | `Condition`, its three string types, and the condition type definitions |
| `identifiers.go` | `Identifier`, `IdentifierValue` as a string or an integer, and the identifier definitions |
| `collections.go` | `Collection`, `Collections`, `ParseCollections` and `DeclaredCollections` |
| `name.go` | `Name`, `ParseName`, `NameError`, `Collection.Name` and the segment encoding |
| `internal/schemacopynames/` | Each copy's file name, which the root's exported names and the generator read |
| `internal/schemaconstants/` | Renders the generated file from the copies |
| `internal/cmd/write-schema-constants/` | What `go generate ./...` runs to write it |

## A copy is never edited here

Each copy stays byte-equal to its library file, under that file's `$id`. Where the fleet data
catalog lists this repo as a producer, its `catalog-contracts copied-values` check fails a copy
whose bytes differ. A hand edit here would also leave this module out of step with every other
reader of the file.

So a schema change lands in the library first. Then copy the file here with `cp`, run
`go generate ./...`, and commit the copy and the generated file together.
`TestGeneratedConstantsMatchTheSchemaCopies` fails while the two disagree, in pre-commit and in CI.

## The generated names follow one rule each

| Schema value | Constant |
| --- | --- |
| a condition status, such as `True` | `ConditionTrue` |
| a condition type, such as `StillHolds` | `ConditionTypeStillHolds` |
| a reason of a type, such as `Ready`'s `DependencyOpen` | `ReadyReasonDependencyOpen` |
| an identifier, such as `slate-record` | `IdentifierSlateRecord` |

A reason's constant carries its type, because two types may one day list the same reason. Go's
initialisms apply to the words that `initialisms` in `internal/schemaconstants/source.go` lists.

## Testing

The tests read only the embedded copies, so they need neither the library's checkout nor the
network. The shape test validates with `santhosh-tekuri/jsonschema/v6`, with format assertion on.
It is a test dependency only, and the library imports nothing outside the standard library.

## Releasing

A push to `main` validates on each operating system in `release.yml`'s matrix. Then
go-semantic-release tags, so the
conventional-commit type picks the version. A tag cannot be retracted once the module proxy caches
it, only superseded. `allow-initial-development-versions` holds the module on 0.x.

Then bump the consumers. Each `go.mod` that declares the module is one:

```bash
rg -l datapointchris/gofleetresources ~/tools/*/go.mod ~/tools/*/*/go.mod
```

**Never write the breaking-change trailer in a commit message.** The module path carries no `/vN`
suffix, so a major would leave `go get …@latest` resolving the old version. The
`no-major-release-marker` hook refuses a message that holds the marker.

Recovery from an accidental major is not a history rewrite. Delete the major's releases and tags,
remote and local. Then tag a baseline on `main` above the offending commit and push it. Without the
baseline, the commit stays in the analyzed range, and the next push cuts the major again.
