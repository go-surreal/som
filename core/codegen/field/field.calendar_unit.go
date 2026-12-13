package field

import (
	"github.com/dave/jennifer/jen"
	"github.com/go-surreal/som/core/codegen/def"
)

// CalendarUnit is an integer type of the time package, like time.Month, that
// is stored as its number and limited to the range of valid values.
type CalendarUnit struct {
	*baseField

	// typeName is the name of the type in the time package, which is also
	// the name of its filter.
	typeName string

	minValue int64
	maxValue int64
}

func (f *CalendarUnit) typeGo() jen.Code {
	return jen.Add(f.ptr()).Add(f.typeQual())
}

func (f *CalendarUnit) typeQual() jen.Code {
	return jen.Qual("time", f.typeName)
}

func (f *CalendarUnit) typeConv(_ Context) jen.Code {
	return f.typeGo()
}

func (f *CalendarUnit) TypeDatabase() string {
	return f.optionWrap("int")
}

func (f *CalendarUnit) SchemaStatements(table, prefix string) []string {
	return []string{
		f.defineField(fieldDef{
			Name:   prefix + f.NameDatabase(),
			Table:  table,
			Type:   f.TypeDatabase(),
			Assert: f.withinRange(f.minValue, f.maxValue),
		}),
	}
}

func (f *CalendarUnit) CodeGen() *CodeGen {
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

func (f *CalendarUnit) filterDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), f.filterName(f.typeName)).Types(def.TypeModel)
}

func (f *CalendarUnit) filterInit(ctx Context) (jen.Code, jen.Code) {
	return jen.Qual(ctx.pkgLib(), f.filterName("New"+f.typeName)).Types(def.TypeModel),
		jen.Params(ctx.filterKeyCode(f.NameDatabase()))
}

func (f *CalendarUnit) sortDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), "BaseSort").Types(def.TypeModel)
}

func (f *CalendarUnit) sortInit(ctx Context) jen.Code {
	return jen.Qual(ctx.pkgLib(), "NewBaseSort").Types(def.TypeModel).
		Params(ctx.sortKeyCode(f.NameDatabase()))
}

func (f *CalendarUnit) fieldDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Qual(ctx.pkgDistinct(), "Field").Types(def.TypeModel, f.typeQual())
}

func (f *CalendarUnit) fieldInit(ctx Context) jen.Code {
	return jen.Qual(ctx.pkgDistinct(), "NewField").Types(def.TypeModel, f.typeQual()).
		Call(ctx.sortKeyCode(f.NameDatabase()))
}

func (f *CalendarUnit) cborMarshal(_ Context) jen.Code {
	if f.source.Pointer() {
		return jen.If(jen.Id("c").Dot(f.NameGo()).Op("!=").Nil()).Block(
			jen.Id("val").Op(":=").Int().Call(jen.Op("*").Id("c").Dot(f.NameGo())),
			jen.Id("data").Index(jen.Lit(f.NameDatabase())).Op("=").Op("&").Id("val"),
		)
	}

	return jen.Id("data").Index(jen.Lit(f.NameDatabase())).Op("=").Int().Call(jen.Id("c").Dot(f.NameGo()))
}

func (f *CalendarUnit) cborUnmarshal(ctx Context) jen.Code {
	if f.source.Pointer() {
		return jen.Case(jen.Lit(f.NameDatabase())).Block(
			jen.Var().Id("val").Op("*").Int(),
			jen.Qual(ctx.pkgCBOR(), "Unmarshal").Call(jen.Id("raw"), jen.Op("&").Id("val")),
			jen.If(jen.Id("val").Op("!=").Nil()).Block(
				jen.Id("unit").Op(":=").Add(f.typeQual()).Call(jen.Op("*").Id("val")),
				jen.Id("c").Dot(f.NameGo()).Op("=").Op("&").Id("unit"),
			).Else().Block(
				jen.Id("c").Dot(f.NameGo()).Op("=").Nil(),
			),
		)
	}

	return jen.Case(jen.Lit(f.NameDatabase())).Block(
		jen.Var().Id("val").Int(),
		jen.Qual(ctx.pkgCBOR(), "Unmarshal").Call(jen.Id("raw"), jen.Op("&").Id("val")),
		jen.Id("c").Dot(f.NameGo()).Op("=").Add(f.typeQual()).Call(jen.Id("val")),
	)
}
