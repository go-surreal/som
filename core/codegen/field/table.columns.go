package field

import (
	"github.com/iancoleman/strcase"
)

// columnTable is a table that is only a named set of columns, without an id
// type or table features.
type columnTable struct {
	Name   string
	Fields []Field
}

func (t *columnTable) fileName(kind string) string {
	return kind + "." + strcase.ToSnake(t.Name) + ".go"
}

func (t *columnTable) GetFields() []Field {
	return t.Fields
}

func (t *columnTable) NameGo() string {
	return t.Name
}

func (t *columnTable) NameGoLower() string {
	return strcase.ToLowerCamel(t.Name)
}

func (t *columnTable) NameDatabase() string {
	return strcase.ToSnake(t.Name)
}
