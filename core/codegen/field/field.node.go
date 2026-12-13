package field

import (
	"fmt"

	"github.com/dave/jennifer/jen"
	"github.com/go-surreal/som/core/codegen/def"
	"github.com/go-surreal/som/core/parser"
)

type Node struct {
	*baseField

	source *parser.FieldNode
	table  *NodeTable
}

func (f *Node) typeGo() jen.Code {
	return jen.Add(f.ptr()).Qual(f.SourcePkg, f.table.NameGo())
}

func (f *Node) typeConv(_ Context) jen.Code {
	return jen.Op("*").Id(f.table.NameGoLower() + "Link")
}

func (f *Node) TypeDatabase() string {
	// Linked records are always considered optional.
	return fmt.Sprintf("option<record<%s>>", f.table.NameDatabase())
}

func (f *Node) SchemaStatements(table, prefix string) []string {
	return f.define(table, prefix, f.TypeDatabase())
}

func (f *Node) Table() *NodeTable {
	return f.table
}

func (f *Node) Target() Named {
	return f.table
}

func (f *Node) TargetTables() []*NodeTable {
	return []*NodeTable{f.table}
}

// IsPointer reports whether the model field is a pointer to the related node.
func (f *Node) IsPointer() bool {
	return f.source.Pointer()
}

func (f *Node) CodeGen() *CodeGen {
	return &CodeGen{
		filterDefine: f.filterDefine,
		filterInit:   f.filterInit,
		filterFunc:   f.filterFunc,

		sortDefine: nil,
		sortInit:   nil,
		sortFunc:   f.sortFunc,

		fieldFunc: f.fieldFieldFunc,

		cborMarshal:   f.cborMarshal,
		cborUnmarshal: f.cborUnmarshal,
	}
}

func (f *Node) filterDefine(_ Context) jen.Code {
	return jen.Id(f.table.NameGoLower()).Types(def.TypeModel)
}

func (f *Node) filterInit(_ Context) (jen.Code, jen.Code) {
	return jen.Id("new" + f.table.NameGo()).Types(def.TypeModel), nil
}

func (f *Node) filterFunc(ctx Context) jen.Code {
	return f.nestedFilterFunc(ctx, f.filterDefine(ctx), jen.Id("new"+f.table.NameGo()).Types(def.TypeModel))
}

func (f *Node) sortFunc(ctx Context) jen.Code {
	return f.nestedKeyFunc(ctx, f.table.NameGoLower(), "new"+f.table.NameGo())
}

func (f *Node) fieldFieldFunc(ctx Context) jen.Code {
	return f.nestedKeyFunc(ctx, f.table.NameGoLower(), "new"+f.table.NameGo())
}

func (f *Node) cborMarshal(_ Context) jen.Code {
	// Node fields: convert to link (only ID, not full object)
	convFuncName := "to" + f.table.NameGo() + "Link"
	if f.source.Pointer() {
		convFuncName += fnSuffixPtr
	}

	// For non-pointer fields, the conversion can still return nil if node has no ID
	// We need to check the result and only add if not nil
	if !f.source.Pointer() {
		return jen.If(
			jen.Id("link").Op(":=").Id(convFuncName).Call(jen.Id("c").Dot(f.NameGo())),
			jen.Id("link").Op("!=").Nil(),
		).Block(
			jen.Id("data").Index(jen.Lit(f.NameDatabase())).Op("=").Id("link"),
		)
	}

	// Pointer fields: check if non-nil before converting
	return jen.If(jen.Id("c").Dot(f.NameGo()).Op("!=").Nil()).Block(
		jen.Id("data").Index(jen.Lit(f.NameDatabase())).Op("=").Id(convFuncName).Call(jen.Id("c").Dot(f.NameGo())),
	)
}

func (f *Node) cborUnmarshal(ctx Context) jen.Code {
	// Node fields: unmarshal through link (only ID, not full object)
	// convVal is always *nodeLink, but we convert differently based on field type
	toFuncName := "from" + f.table.NameGo() + "Link"
	if f.source.Pointer() {
		toFuncName += fnSuffixPtr
	}

	return jen.Case(jen.Lit(f.NameDatabase())).BlockFunc(func(g *jen.Group) {
		g.Var().Id("convVal").Op("*").Id(f.table.NameGoLower() + "Link")
		g.Qual(ctx.pkgCBOR(), "Unmarshal").Call(jen.Id("raw"), jen.Op("&").Id("convVal"))
		g.Id("c").Dot(f.NameGo()).Op("=").Id(toFuncName).Call(jen.Id("convVal"))
	})
}
