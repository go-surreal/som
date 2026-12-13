//nolint:dupl // Mirrors FieldEdge, as both are thin references to another model.
package parser

import (
	"github.com/wzshiming/gotype"
)

// FieldNode is a record link to a node model.
type FieldNode struct {
	fieldBase
	Node string
}

func (f *FieldNode) Match(elem gotype.Type, ctx *FieldContext) bool {
	return elem.Kind() == gotype.Struct && IsNode(elem, ctx.OutPkg)
}

func (f *FieldNode) Parse(t gotype.Type, elem gotype.Type, _ *FieldContext) (Field, error) {
	return &FieldNode{fieldBase: newBase(t.Name()), Node: elem.Name()}, nil
}

func (f *FieldNode) Validate() error {
	return f.validateWithoutAsserts("a record link does not support constraints")
}

func (f *FieldNode) Verify(out *Output) error {
	return f.verifyReference(out, "node", f.Node, nodeExists)
}
