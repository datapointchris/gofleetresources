# gofleetresources — Claude Code instructions

A public Go library of the fleet's resource shape, released as git tags. fleet, slate's CLI and the
fleet daemon import it. Its tier is `fleet`, so it names the fleet's services and collections
freely. `README.md` is what a consumer reads, and the godoc is the rest of the product.

## Layout

| Path | Holds |
| --- | --- |
| `*-schema.json` | Byte copies of four of the fleet library's schemas, each under the library's `$id` |
| `schema_copies.go` | `SchemaCopies`, the embedded copies, their file names, and the `go:generate` line |
| `schema_constants_generated.go` | Each condition status, condition type, reason and identifier as a constant, and their definitions |
| `resource.go` | `Resource`, `Metadata`, `Relation` and `Status`. `Status.Extra` keeps a kind's own status keys |
| `conditions.go` | `Condition`, its three string types, and the condition type definitions |
| `identifiers.go` | `Identifier`, `IdentifierValue` as a string or an integer, and the identifier definitions |
| `collections.go` | `Collection`, `Collections`, `ParseCollections` and `DeclaredCollections` |
| `name.go` | `Name`, `ParseName`, `NameError`, `Collection.Name` and the segment encoding |
| `internal/schemaconstants/` | Renders the generated file from the copies |
| `internal/cmd/write-schema-constants/` | What `go generate ./...` runs to write it |

## A copy is never edited here

The fleet data catalog makes a contract from each library file, and records the file's sha256 as
`sourceSha256`. Its `catalog-contracts copied-values` check reads this repo as a public producer,
and fails a copy whose bytes hash differently. A hand edit here would fail that check, and would
also leave this module out of step with every other reader of the file.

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
network. The shape test validates with `santhosh-tekuri/jsonschema/v6`, the validator that the
fleet's other Go modules use, with format assertion on. It is a test dependency only, and the
library imports nothing outside the standard library.

## Releasing

A push to `main` validates on three operating systems, then go-semantic-release tags, so the
conventional-commit type picks the version. A tag cannot be retracted once the module proxy caches
it, only superseded. `allow-initial-development-versions` holds the module on 0.x.

Then bump the consumers. Each `go.mod` that declares the module is one:

```bash
rg -l datapointchris/gofleetresources ~/tools/*/go.mod ~/tools/*/*/go.mod
```

**Never write the breaking-change trailer in a commit message.** The module path carries no `/vN`
suffix, so a major would leave `go get …@latest` resolving the old version. The
`no-major-release-marker` hook refuses a message that holds the marker. goclikit's `CLAUDE.md`
§ "Never write the breaking-change trailer in a commit message" holds the full reasoning and the
recovery from an accidental major.
