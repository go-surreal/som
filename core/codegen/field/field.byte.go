package field

import (
	"math"

	"github.com/dave/jennifer/jen"
	"github.com/go-surreal/som/core/codegen/def"
	"github.com/go-surreal/som/core/parser"
)

type Byte struct {
	*baseField

	source *parser.FieldByte
}

func (f *Byte) typeGo() jen.Code {
	return jen.Add(f.ptr()).Byte()
}

func (f *Byte) typeConv(_ Context) jen.Code {
	return f.typeGo()
}

func (f *Byte) TypeDatabase() string {
	return f.optionWrap("int")
}

func (f *Byte) SchemaStatements(table, prefix string) []string {
	return []string{
		f.defineField(fieldDef{
			Name:   prefix + f.NameDatabase(),
			Table:  table,
			Type:   f.TypeDatabase(),
			Assert: f.withinRange(0, math.MaxUint8),
		}),
	}
}

func (f *Byte) CodeGen() *CodeGen {
	return &CodeGen{
		filterDefine: f.filterDefine,
		filterInit:   f.filterInit,
		filterFunc:   nil,

		sortDefine: f.sortDefine,
		sortInit:   f.sortInit,
		sortFunc:   nil,

		fieldDefine: f.fieldDefine,
		fieldInit:   f.fieldInit,

		cborMarshal:   f.marshalValue,
		cborUnmarshal: f.unmarshalValue,
	}
}

func (f *Byte) fieldDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Qual(ctx.pkgDistinct(), "Field").Types(def.TypeModel, jen.Byte())
}

func (f *Byte) fieldInit(ctx Context) jen.Code {
	return jen.Qual(ctx.pkgDistinct(), "NewField").Types(def.TypeModel, jen.Byte()).
		Call(jen.Id("keyed").Call(jen.Id("key"), jen.Lit(f.NameDatabase())))
}

// IMP: https://github.com/orgs/surrealdb/discussions/1451

func (f *Byte) filterDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), f.filterName("Byte")).Types(def.TypeModel)
}

func (f *Byte) filterInit(ctx Context) (jen.Code, jen.Code) {
	return jen.Qual(ctx.pkgLib(), f.filterName("NewByte")).Types(def.TypeModel),
		jen.Params(jen.Qual(ctx.pkgLib(), "Field").Call(jen.Id("key"), jen.Lit(f.NameDatabase())))
}

func (f *Byte) sortDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), "BaseSort").Types(def.TypeModel)
}

func (f *Byte) sortInit(ctx Context) jen.Code {
	return jen.Qual(ctx.pkgLib(), "NewBaseSort").Types(def.TypeModel).
		Params(jen.Id("keyed").Call(jen.Id("key"), jen.Lit(f.NameDatabase())))
}
