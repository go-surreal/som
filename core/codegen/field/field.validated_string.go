package field

import (
	"github.com/dave/jennifer/jen"
	"github.com/go-surreal/som/core/codegen/def"
)

// ValidatedString is a string type of som, like som.Email, whose values the
// database checks with a string function.
type ValidatedString struct {
	*baseField

	// typeName is the name of the type in the som package, which is also
	// the name of its filter.
	typeName string

	// validator is the SurrealQL function that checks a value.
	validator string
}

func (f *ValidatedString) typeGo() jen.Code {
	return jen.Add(f.ptr()).Add(f.typeQual())
}

func (f *ValidatedString) typeQual() jen.Code {
	return jen.Qual(f.TargetPkg, f.typeName)
}

func (f *ValidatedString) typeConv(_ Context) jen.Code {
	return f.typeGo()
}

func (f *ValidatedString) TypeDatabase() string {
	return f.optionWrap("string")
}

func (f *ValidatedString) SchemaStatements(table, prefix string) []string {
	return f.validatedStringStatements(table, prefix, f.validator)
}

func (f *ValidatedString) CodeGen() *CodeGen {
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

func (f *ValidatedString) fieldDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Qual(ctx.pkgDistinct(), "Field").Types(def.TypeModel, f.typeQual())
}

func (f *ValidatedString) fieldInit(ctx Context) jen.Code {
	return f.distinctInit(ctx, jen.Id("keyed").Call(jen.Id("key"), jen.Lit(f.NameDatabase())))
}

// distinctInit returns the construction of the distinct field for the given key.
func (f *ValidatedString) distinctInit(ctx Context, key jen.Code) jen.Code {
	return jen.Qual(ctx.pkgDistinct(), "NewField").Types(def.TypeModel, f.typeQual()).Call(key)
}

func (f *ValidatedString) filterDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), f.filterName(f.typeName)).Types(def.TypeModel)
}

func (f *ValidatedString) filterInit(ctx Context) (jen.Code, jen.Code) {
	return jen.Qual(ctx.pkgLib(), f.filterName("New"+f.typeName)).Types(def.TypeModel),
		jen.Params(jen.Qual(ctx.pkgLib(), "Field").Call(jen.Id("key"), jen.Lit(f.NameDatabase())))
}

func (f *ValidatedString) sortDefine(ctx Context) jen.Code {
	return jen.Id(f.NameGo()).Op("*").Qual(ctx.pkgLib(), "BaseSort").Types(def.TypeModel)
}

func (f *ValidatedString) sortInit(ctx Context) jen.Code {
	return jen.Qual(ctx.pkgLib(), "NewBaseSort").Types(def.TypeModel).
		Params(jen.Id("keyed").Call(jen.Id("key"), jen.Lit(f.NameDatabase())))
}
