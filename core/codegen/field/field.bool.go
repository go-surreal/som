package field

import (
	"github.com/dave/jennifer/jen"
	"github.com/go-surreal/som/core/codegen/def"
	"github.com/go-surreal/som/core/parser"
)

type Bool struct {
	*baseField

	source *parser.FieldBool
}

func (f *Bool) typeGo() jen.Code {
	return jen.Add(f.ptr()).Bool()
}

func (f *Bool) typeConv(_ Context) jen.Code {
	return f.typeGo()
}

func (f *Bool) TypeDatabase() string {
	return f.optionWrap("bool")
}

func (f *Bool) SchemaStatements(table, prefix string) []string {
	return f.define(table, prefix, f.TypeDatabase())
}

func (f *Bool) CodeGen() *CodeGen {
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

func (f *Bool) filterDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), f.filterName("Bool")).Types(def.TypeModel)
}

func (f *Bool) filterInit(ctx Context) (jen.Code, jen.Code) {
	return jen.Qual(ctx.pkgLib(), f.filterName("NewBool")).Types(def.TypeModel),
		jen.Params(ctx.filterKeyCode(f.NameDatabase()))
}

func (f *Bool) sortDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), "BaseSort").Types(def.TypeModel)
}

func (f *Bool) sortInit(ctx Context) jen.Code {
	return jen.Qual(ctx.pkgLib(), "NewBaseSort").Types(def.TypeModel).
		Params(ctx.sortKeyCode(f.NameDatabase()))
}

func (f *Bool) fieldDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Qual(ctx.pkgDistinct(), "Field").Types(def.TypeModel, jen.Bool())
}

func (f *Bool) fieldInit(ctx Context) jen.Code {
	return jen.Qual(ctx.pkgDistinct(), "NewField").Types(def.TypeModel, jen.Bool()).
		Call(ctx.sortKeyCode(f.NameDatabase()))
}
