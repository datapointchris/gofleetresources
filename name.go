package gofleetresources

import (
	"fmt"
	"maps"
	"net/url"
	"strings"
)

// Name is a resource's name, parsed against the collection whose pattern it matched.
// ParseName and Collection.Name build one.
type Name struct {
	collection Collection
	segments   map[string]string
}

// Collection returns the collection that holds the named resource.
func (n Name) Collection() Collection {
	return n.collection.clone()
}

// Service returns the service that serves the named resource, such as slate or github.
func (n Name) Service() string {
	return n.collection.Service
}

// ID returns the name's id segment, decoded.
func (n Name) ID() string {
	return n.segments["id"]
}

// Segment returns the decoded value of the template variable called variable, such as owner in
// github/{owner}/{repo}/pulls/{id}, and false where the collection's template has no such
// variable.
func (n Name) Segment(variable string) (string, bool) {
	value, ok := n.segments[variable]
	return value, ok
}

// String returns the name as it is written, each segment percent-encoded.
func (n Name) String() string {
	return expand(n.collection.NameTemplate, n.segments)
}

// APIPath returns the route at which the name's service serves the resource, with each
// placeholder taking the segment of the same name, encoded. It returns false where the
// collection declares no route.
func (n Name) APIPath() (string, bool) {
	if n.collection.APIPath == "" {
		return "", false
	}
	return expand(n.collection.APIPath, n.segments), true
}

// NameGrammar is the form of every resource name, apart from a vendor's collection, which
// declares its own pattern.
const NameGrammar = "<service>/<collection>/<id>, with the id percent-encoded as one path segment"

// NameError says why a string is not a resource name. Its message names the grammar, and the
// collections near the name with an example of each.
type NameError struct {
	// Name is the string that was refused.
	Name string
	// Near holds the collections of the service that the name starts with, or every collection
	// where no service matches.
	Near []Collection
	// Matched holds each collection whose pattern matched, where more than one did.
	Matched []Collection
}

func (e *NameError) Error() string {
	if len(e.Matched) > 1 {
		keys := make([]string, 0, len(e.Matched))
		for _, collection := range e.Matched {
			keys = append(keys, collection.Key)
		}
		return fmt.Sprintf("%s matches more than one collection: %s", e.Name, strings.Join(keys, ", "))
	}
	forms := make([]string, 0, len(e.Near))
	for _, collection := range e.Near {
		form := collection.NameTemplate
		if len(collection.Examples) > 0 {
			form += ", such as " + collection.Examples[0]
		}
		forms = append(forms, form)
	}
	message := fmt.Sprintf("%s is not a resource name. A name is %s.", e.Name, NameGrammar)
	if len(forms) == 0 {
		return message
	}
	return fmt.Sprintf("%s Its collections are %s.", message, strings.Join(forms, "; "))
}

// ParseName reads raw as a resource's name, against the collections whose patterns it may match.
// It refuses a name that matches no collection's pattern, or more than one, with a *NameError.
func ParseName(raw string, collections Collections) (Name, error) {
	var matched []Collection
	for _, collection := range collections.list {
		if collection.pattern.MatchString(raw) {
			matched = append(matched, collection)
		}
	}
	switch len(matched) {
	case 0:
		return Name{}, &NameError{Name: raw, Near: near(raw, collections)}
	case 1:
	default:
		return Name{}, &NameError{Name: raw, Matched: matched}
	}
	collection := matched[0]
	written := strings.Split(raw, "/")
	if len(written) != len(collection.template) {
		return Name{}, fmt.Errorf("%s matches collection %s's pattern and has %d segments, where its template %s has %d",
			raw, collection.Key, len(written), collection.NameTemplate, len(collection.template))
	}
	segments := map[string]string{}
	for i, part := range collection.template {
		if part.variable == "" {
			if written[i] != part.literal {
				return Name{}, fmt.Errorf("%s matches collection %s's pattern and has %s where its template %s has %s",
					raw, collection.Key, written[i], collection.NameTemplate, part.literal)
			}
			continue
		}
		value, err := url.PathUnescape(written[i])
		if err != nil {
			return Name{}, fmt.Errorf("%s: its %s segment: %w", raw, part.variable, err)
		}
		segments[part.variable] = value
	}
	return Name{collection: collection, segments: segments}, nil
}

// near returns the collections of the service that raw starts with, or every collection where
// none is.
func near(raw string, collections Collections) []Collection {
	service, _, _ := strings.Cut(raw, "/")
	var same []Collection
	for _, collection := range collections.list {
		if collection.Service == service {
			same = append(same, collection)
		}
	}
	if len(same) > 0 {
		return same
	}
	return collections.All()
}

// Name builds the name of the resource in the collection whose template variables take values,
// such as {"id": "4048"}, percent-encoding each value as one segment. It refuses values that
// leave a variable empty or name one that the template lacks. It also refuses a name that fails
// the collection's pattern.
func (c Collection) Name(values map[string]string) (Name, error) {
	if c.pattern == nil {
		return Name{}, fmt.Errorf("collection %s was not read from a collections schema, so it has no pattern to check a name against", c.Key)
	}
	segments := maps.Clone(values)
	for _, part := range c.template {
		if part.variable == "" {
			continue
		}
		if segments[part.variable] == "" {
			return Name{}, fmt.Errorf("a name in collection %s needs its %s, as %s names it", c.Key, part.variable, c.NameTemplate)
		}
	}
	for variable := range segments {
		if !c.hasVariable(variable) {
			return Name{}, fmt.Errorf("collection %s's template %s has no %s", c.Key, c.NameTemplate, variable)
		}
	}
	name := Name{collection: c, segments: segments}
	if written := name.String(); !c.pattern.MatchString(written) {
		return Name{}, fmt.Errorf("%s is not a name in collection %s, whose names match %s", written, c.Key, c.Pattern)
	}
	return name, nil
}

func (c Collection) hasVariable(variable string) bool {
	for _, part := range c.template {
		if part.variable == variable {
			return true
		}
	}
	return false
}

// expand replaces each {variable} in template with its value, percent-encoded as one segment.
func expand(template string, values map[string]string) string {
	var built strings.Builder
	rest := template
	for {
		open := strings.IndexByte(rest, '{')
		if open < 0 {
			built.WriteString(rest)
			return built.String()
		}
		closing := strings.IndexByte(rest[open:], '}')
		if closing < 0 {
			built.WriteString(rest)
			return built.String()
		}
		built.WriteString(rest[:open])
		built.WriteString(encodeSegment(values[rest[open+1:open+closing]]))
		rest = rest[open+closing+1:]
	}
}

// encodeSegment percent-encodes each byte outside [A-Za-z0-9._~-], as RFC 3986 encodes a path
// segment, with uppercase hex digits.
func encodeSegment(value string) string {
	var encoded strings.Builder
	for i := range len(value) {
		b := value[i]
		if isUnreserved(b) {
			encoded.WriteByte(b)
			continue
		}
		fmt.Fprintf(&encoded, "%%%02X", b)
	}
	return encoded.String()
}

func isUnreserved(b byte) bool {
	return 'A' <= b && b <= 'Z' || 'a' <= b && b <= 'z' || '0' <= b && b <= '9' ||
		b == '-' || b == '.' || b == '_' || b == '~'
}
