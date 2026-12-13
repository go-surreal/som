//nolint:dupl // Mirrors View, as both implement the same handler over the shared column helpers.
package parser

import (
	"github.com/wzshiming/gotype"
)

// The sink marker (som.Sink) contributes no column.
var sinkKind = columnTableKind{
	name:     "sink",
	marker:   "Sink",
	idReason: "a sink record is discarded and has no addressable id",
}

// Sink is a write-only ingestion table backed by a DEFINE TABLE ... DROP
// statement. It has a struct shape (its columns) like a Node but no ID,
// no features and only create operations; rows are discarded immediately
// after write, so they cannot be read back or linked to.
//
// It is also its own TypeHandler.
type Sink struct {
	Name   string
	Fields []Field
}

func (s *Sink) Match(t gotype.Type, ctx *TypeContext) bool {
	return IsSink(t, ctx.OutPkg)
}

func (s *Sink) Handle(t gotype.Type, ctx *TypeContext) error {
	sink, err := ParseSink(t, ctx)
	if err != nil {
		return err
	}
	ctx.Output.Sinks = append(ctx.Output.Sinks, sink)
	return nil
}

func (s *Sink) Validate(ctx *TypeContext) error {
	return validateColumnTables(sinkKind, ctx.Output.Sinks, func(sink *Sink) (string, []Field) {
		return sink.Name, sink.Fields
	}, ctx.Output)
}

func IsSink(t gotype.Type, outPkg string) bool {
	return embedsSomType(t, outPkg, "Sink")
}

func ParseSink(v gotype.Type, ctx *TypeContext) (*Sink, error) {
	fields, err := parseColumns(v, ctx, sinkKind)
	if err != nil {
		return nil, err
	}

	return &Sink{Name: v.Name(), Fields: fields}, nil
}
