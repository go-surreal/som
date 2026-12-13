//nolint:dupl // Mirrors FieldNode, as both are thin references to another model.
package parser

import (
	"github.com/wzshiming/gotype"
)

// FieldEdge is a reference to an edge model.
type FieldEdge struct {
	fieldBase
	Edge string
}

func (f *FieldEdge) Match(elem gotype.Type, ctx *FieldContext) bool {
	return elem.Kind() == gotype.Struct && IsEdge(elem, ctx.OutPkg)
}

func (f *FieldEdge) Parse(t gotype.Type, elem gotype.Type, _ *FieldContext) (Field, error) {
	return &FieldEdge{fieldBase: newBase(t.Name()), Edge: elem.Name()}, nil
}

func (f *FieldEdge) Validate() error {
	// Edges are not real fields in the database schema, so there is no
	// DEFINE FIELD statement a constraint could attach to.
	return f.validateWithoutAsserts("an edge does not support constraints")
}

func (f *FieldEdge) Verify(out *Output) error {
	return f.verifyReference(out, "edge", f.Edge, edgeExists)
}
