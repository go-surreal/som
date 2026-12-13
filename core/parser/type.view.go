//nolint:dupl // Mirrors Sink, as both implement the same handler over the shared column helpers.
package parser

import (
	"github.com/wzshiming/gotype"
)

// The view marker (som.View) contributes no queryable column.
// The record id is read into som.View during conversion, but
// no id filter is generated: a view's id may be a composite
// (GROUP BY) array that the string-based id filter cannot
// express, so filtering a view by id is intentionally omitted.
var viewKind = columnTableKind{
	name:     "view",
	marker:   "View",
	idReason: "already provided by som.View",
}

// View is a read-only, pre-computed table view. It has a struct shape
// (its projected columns) like a Node, but no ID type, features or
// write operations. The SELECT that populates it is supplied separately
// via a //go:build som definition and linked back by database name.
//
// It is also its own TypeHandler.
type View struct {
	Name   string
	Fields []Field
}

func (v *View) Match(t gotype.Type, ctx *TypeContext) bool {
	return IsView(t, ctx.OutPkg)
}

func (v *View) Handle(t gotype.Type, ctx *TypeContext) error {
	view, err := ParseView(t, ctx)
	if err != nil {
		return err
	}
	ctx.Output.Views = append(ctx.Output.Views, view)
	return nil
}

func (v *View) Validate(ctx *TypeContext) error {
	return validateColumnTables(viewKind, ctx.Output.Views, func(view *View) (string, []Field) {
		return view.Name, view.Fields
	}, ctx.Output)
}

func IsView(t gotype.Type, outPkg string) bool {
	return embedsSomType(t, outPkg, "View")
}

func ParseView(v gotype.Type, ctx *TypeContext) (*View, error) {
	fields, err := parseColumns(v, ctx, viewKind)
	if err != nil {
		return nil, err
	}

	return &View{Name: v.Name(), Fields: fields}, nil
}
