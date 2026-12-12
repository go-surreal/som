package apisnapshot

import (
	"go/types"
	"strings"
)

// reachableTypes collects the generated types that can be reached from what
// the given packages export.
func reachableTypes(packages []*types.Package) map[*types.TypeName]bool {
	walker := &typeWalker{reached: make(map[*types.TypeName]bool)}

	for _, pkg := range packages {
		for _, name := range pkg.Scope().Names() {
			object := pkg.Scope().Lookup(name)
			if object.Exported() {
				walker.visit(object.Type())
			}
		}
	}

	return walker.reached
}

type typeWalker struct {
	reached map[*types.TypeName]bool
}

func (w *typeWalker) visit(typ types.Type) {
	switch typ := typ.(type) {
	case *types.Alias:
		w.visitTypeArguments(typ.TypeArgs())
		w.visit(typ.Rhs())

	case *types.Named:
		w.visitTypeArguments(typ.TypeArgs())
		w.visitNamed(typ.Origin())

	case *types.Pointer:
		w.visit(typ.Elem())

	case *types.Slice:
		w.visit(typ.Elem())

	case *types.Array:
		w.visit(typ.Elem())

	case *types.Chan:
		w.visit(typ.Elem())

	case *types.Map:
		w.visit(typ.Key())
		w.visit(typ.Elem())

	case *types.Signature:
		w.visitSignature(typ)

	case *types.Tuple:
		for variable := range typ.Variables() {
			w.visit(variable.Type())
		}

	case *types.Struct:
		for field := range typ.Fields() {
			if field.Exported() || field.Embedded() {
				w.visit(field.Type())
			}
		}

	case *types.Interface:
		for method := range typ.ExplicitMethods() {
			if method.Exported() {
				w.visit(method.Type())
			}
		}

		for embedded := range typ.EmbeddedTypes() {
			w.visit(embedded)
		}

	case *types.TypeParam:
		w.visit(typ.Constraint())

	case *types.Union:
		for term := range typ.Terms() {
			w.visit(term.Type())
		}
	}
}

// visitNamed marks a generated type as reached and follows its fields and
// methods. Types of other modules are not followed, as they are not part of
// the generated API.
func (w *typeWalker) visitNamed(named *types.Named) {
	typeName := named.Obj()

	if w.reached[typeName] || typeName.Pkg() == nil || !strings.HasPrefix(typeName.Pkg().Path(), generatedImport) {
		return
	}

	w.reached[typeName] = true

	for parameter := range named.TypeParams().TypeParams() {
		w.visit(parameter.Constraint())
	}

	w.visit(named.Underlying())

	for method := range named.Methods() {
		if method.Exported() {
			w.visit(method.Type())
		}
	}
}

func (w *typeWalker) visitSignature(signature *types.Signature) {
	for parameter := range signature.TypeParams().TypeParams() {
		w.visit(parameter.Constraint())
	}

	w.visit(signature.Params())
	w.visit(signature.Results())
}

func (w *typeWalker) visitTypeArguments(arguments *types.TypeList) {
	for argument := range arguments.Types() {
		w.visit(argument)
	}
}
