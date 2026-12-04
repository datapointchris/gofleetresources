// Package gofleetresources holds the one shape in which every fleet service prints a resource:
// its conditions, the identifiers that other stores join on, and the parser for a resource's
// name.
//
// The types follow four JSON Schemas that the fleet library, terminal-library-fleet, owns. The
// module embeds a byte copy of each in SchemaCopies. The constants for each condition status,
// condition type, reason and identifier are generated from those copies.
//
// A reader parses a name against the collections that the collections schema declares:
//
//	collections := gofleetresources.DeclaredCollections()
//	name, err := gofleetresources.ParseName("github/datapointchris/slate/pulls/412", collections)
//	if err != nil {
//		return err // a *NameError, naming the grammar and an example of each nearby collection
//	}
//	name.Service()         // "github"
//	name.ID()              // "412"
//	name.Segment("repo")   // "slate", true
//	name.APIPath()         // "/repos/datapointchris/slate/pulls/412", true
package gofleetresources
