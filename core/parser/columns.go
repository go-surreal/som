package parser

import (
	"fmt"
	"go/ast"
	"strings"

	"github.com/wzshiming/gotype"
)

// columnTableKind describes a table that is a plain set of columns behind a
// som marker embed, like a view or a sink.
type columnTableKind struct {
	// name is how the kind is called in errors.
	name string

	// marker is the name of the som type the model embeds.
	marker string

	// idReason explains why the model cannot declare an ID field.
	idReason string
}

// embedsMarker reports whether the given struct type embeds a field the
// given function accepts.
func embedsMarker(t gotype.Type, isMarker func(field gotype.Type) bool) bool {
	if t.Kind() != gotype.Struct {
		return false
	}

	for i := range t.NumField() {
		field := t.Field(i)

		if field.IsAnonymous() && isMarker(field) {
			return true
		}
	}

	return false
}

// embedsSomType reports whether the given struct type embeds the non-generic
// som type of the given name.
func embedsSomType(t gotype.Type, outPkg, name string) bool {
	return embedsMarker(t, func(field gotype.Type) bool {
		return field.Name() == name && field.Elem().Name() == name && field.Elem().PkgPath() == outPkg
	})
}

// parseColumns parses the exported fields of a column table model. The marker
// embed contributes no column.
func parseColumns(t gotype.Type, ctx *TypeContext, kind columnTableKind) ([]Field, error) {
	var fields []Field

	for i := range t.NumField() {
		structField := t.Field(i)

		if !ast.IsExported(structField.Name()) {
			continue
		}

		if structField.IsAnonymous() {
			if structField.Elem().PkgPath() == ctx.OutPkg && structField.Name() == kind.marker {
				continue
			}

			return nil, fmt.Errorf("%s %s: anonymous field %s not allowed", kind.name, t.Name(), structField.Name())
		}

		if strings.ToLower(structField.Name()) == "id" {
			return nil, fmt.Errorf("%s %s: field ID not allowed, %s", kind.name, t.Name(), kind.idReason)
		}

		field, err := ctx.ParseField(structField)
		if err != nil {
			return nil, err
		}

		fields = append(fields, field)
	}

	return fields, nil
}

// validateColumnTables validates the fields of all tables of a kind, and that
// their names are unique.
func validateColumnTables[T any](kind columnTableKind, tables []T, columnsOf func(T) (string, []Field), out *Output) error {
	names := make([]string, len(tables))

	for i, table := range tables {
		name, fields := columnsOf(table)
		names[i] = name

		if err := validateFields(kind.name+" "+name, fields, out); err != nil {
			return err
		}
	}

	if duplicate, ok := hasDuplicates(names); ok {
		return fmt.Errorf("duplicate %s name %q", kind.name, duplicate)
	}

	return nil
}
