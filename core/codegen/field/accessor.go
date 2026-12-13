package field

import (
	"github.com/dave/jennifer/jen"
	"github.com/go-surreal/som/core/codegen/def"
)

// filterReceiver returns the type the filter methods of the current table are
// declared on, which is overridden for the fields reached through an edge.
func filterReceiver(ctx Context) jen.Code {
	if ctx.Receiver != nil {
		return ctx.Receiver
	}

	return jen.Id(ctx.Table.NameGoLower()).Types(def.TypeModel)
}

// nestedFilterFunc returns the filter method leading from the table into the
// filter of the element behind the field, like a struct or a record link.
func (f *baseField) nestedFilterFunc(ctx Context, filterType, filterConstructor jen.Code) jen.Code {
	return jen.Func().
		Params(jen.Id("n").Add(filterReceiver(ctx))).
		Id(f.NameGo()).Params().
		Add(filterType).
		Block(
			jen.Return(jen.Add(filterConstructor).
				Params(jen.Qual(ctx.pkgLib(), "Field").Call(jen.Id("n").Dot("Key"), jen.Lit(f.NameDatabase())))))
}

// nestedKeyFunc returns the sort or field method leading from the table into
// the type of the element behind the field.
func (f *baseField) nestedKeyFunc(ctx Context, typeName, constructorName string) jen.Code {
	return jen.Func().
		Params(jen.Id("n").Id(ctx.Table.NameGoLower()).Types(def.TypeModel)).
		Id(f.NameGo()).Params().
		Id(typeName).Types(def.TypeModel).
		Block(
			jen.Return(jen.Id(constructorName).Types(def.TypeModel).
				Params(jen.Id("keyed").Call(jen.Id("n").Dot("key"), jen.Lit(f.NameDatabase())))))
}
