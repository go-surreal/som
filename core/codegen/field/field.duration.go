package field

import (
	"path"

	"github.com/dave/jennifer/jen"
	"github.com/go-surreal/som/core/codegen/def"
	"github.com/go-surreal/som/core/parser"
)

type Duration struct {
	*baseField

	source *parser.FieldDuration
}

func (f *Duration) typeGo() jen.Code {
	return jen.Add(f.ptr()).Qual("time", "Duration")
}

func (f *Duration) typeConv(ctx Context) jen.Code {
	return jen.Add(f.ptr()).Qual(path.Join(ctx.TargetPkg, def.PkgTypes), "Duration")
}

func (f *Duration) TypeDatabase() string {
	return f.optionWrap("duration")
}

func (f *Duration) SchemaStatements(table, prefix string) []string {
	return f.define(table, prefix, f.TypeDatabase())
}

func (f *Duration) CodeGen() *CodeGen {
	return &CodeGen{
		filterDefine: f.filterDefine,
		filterInit:   f.filterInit,
		filterFunc:   nil,

		sortDefine: f.sortDefine,
		sortInit:   f.sortInit,
		sortFunc:   nil,

		fieldDefine: f.fieldDefine,
		fieldInit:   f.fieldInit,

		cborMarshal:   f.cborMarshal,
		cborUnmarshal: f.cborUnmarshal,
	}
}

func (f *Duration) filterDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), f.filterName("Duration")).Types(def.TypeModel)
}

func (f *Duration) filterInit(ctx Context) (jen.Code, jen.Code) {
	return jen.Qual(ctx.pkgLib(), f.filterName("NewDuration")).Types(def.TypeModel),
		jen.Params(ctx.filterKeyCode(f.NameDatabase()))
}

func (f *Duration) sortDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), "BaseSort").Types(def.TypeModel)
}

func (f *Duration) sortInit(ctx Context) jen.Code {
	return jen.Qual(ctx.pkgLib(), "NewBaseSort").Types(def.TypeModel).
		Params(ctx.sortKeyCode(f.NameDatabase()))
}

func (f *Duration) fieldDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Qual(ctx.pkgDistinct(), "Field").Types(def.TypeModel, jen.Qual("time", "Duration"))
}

func (f *Duration) fieldInit(ctx Context) jen.Code {
	factory := "NewDurationField"
	if f.source.Pointer() {
		factory = "NewDurationPtrField"
	}
	return jen.Qual(ctx.pkgDistinct(), factory).Types(def.TypeModel).
		Call(ctx.sortKeyCode(f.NameDatabase()))
}

func (f *Duration) cborMarshal(ctx Context) jen.Code {
	return f.marshalWrapped(ctx, "Duration", "Duration")
}

func (f *Duration) cborUnmarshal(ctx Context) jen.Code {
	helper := "UnmarshalDuration"
	if f.source.Pointer() {
		helper = "UnmarshalDurationPtr"
	}

	return jen.Case(jen.Lit(f.NameDatabase())).Block(
		jen.Id("c").Dot(f.NameGo()).Op(",").Id("_").Op("=").Qual(ctx.pkgCBOR(), helper).Call(jen.Id("raw")),
	)
}
