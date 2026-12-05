package formula

import (
	"fmt"
	"sort"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server-go/internal/meta"
)

// MaxHops is how many lookups a path may follow: a.b is one, a.b.c two. Each
// hop is another batch of queries when records are read, so it stays low.
const MaxHops = 3

// Identifiers is every field, path and variable name a formula reads.
func Identifiers(expr Expr) map[string]bool {
	found := map[string]bool{}
	var walk func(Expr)
	walk = func(expr Expr) {
		switch e := expr.(type) {
		case identifier:
			found[e.name] = true
		case unary:
			walk(e.operand)
		case binary:
			walk(e.left)
			walk(e.right)
		case call:
			for _, arg := range e.args {
				walk(arg)
			}
		}
	}
	walk(expr)
	return found
}

// RelationshipPaths is the names that read through a lookup, such as
// primaryGroup.name, sorted. $User.name has a dot but is a variable.
func RelationshipPaths(expr Expr) []string {
	var paths []string
	for name := range Identifiers(expr) {
		if !strings.HasPrefix(name, "$") && strings.Contains(name, ".") {
			paths = append(paths, name)
		}
	}
	sort.Strings(paths)
	return paths
}

// SourceRelationshipPaths is RelationshipPaths for formula text; text that
// does not parse reads no paths.
func SourceRelationshipPaths(source string) []string {
	expr, err := Parse(source)
	if err != nil {
		return nil
	}
	return RelationshipPaths(expr)
}

// Resolve walks a path through the objects and returns the field it ends
// on, or an error saying why the path cannot exist.
func Resolve(path string, from meta.ObjectSchema, schemas map[string]meta.ObjectSchema) (meta.FieldDef, error) {
	fail := func(format string, args ...any) (meta.FieldDef, error) {
		return meta.FieldDef{}, &Error{fmt.Sprintf(format, args...)}
	}
	segments := strings.Split(path, ".")
	if len(segments) < 2 {
		return fail("'%s' is not a relationship path", path)
	}
	if hops := len(segments) - 1; hops > MaxHops {
		return fail("'%s' follows %d lookups; at most %d are allowed", path, hops, MaxHops)
	}
	current := from
	for _, segment := range segments[:len(segments)-1] {
		field, ok := current.Field(segment)
		if !ok {
			return fail("'%s' is not a field on %s", segment, current.Label)
		}
		if field.Type != meta.TypeReference || field.ReferenceTo == nil {
			return fail("'%s' on %s is not a lookup, so nothing can be read through it", segment, current.Label)
		}
		next, ok := schemas[*field.ReferenceTo]
		if !ok {
			return fail("'%s' points at unknown object '%s'", segment, *field.ReferenceTo)
		}
		current = next
	}
	last := segments[len(segments)-1]
	field, ok := current.Field(last)
	if !ok {
		return fail("'%s' is not a field on %s", last, current.Label)
	}
	if field.IsComputed() {
		return fail("'%s' reads %s's formula field '%s'. Formulas cannot read other formulas; reference the fields it is built from instead",
			path, current.Label, field.Label)
	}
	return field, nil
}
