package field

import (
	"fmt"
	"sort"

	"github.com/go-surreal/som/core/parser"
)

type Def struct {
	Nodes     []*NodeTable
	Unions    []*UnionTable
	Edges     []*EdgeTable
	Views     []*ViewTable
	Sinks     []*SinkTable
	Fragments []*FragmentTable
	Objects   []*DatabaseObject
}

// convertFields converts the parsed fields of the given table or struct.
func convertFields(source *parser.Output, buildConf *BuildConfig, owner string, parsed []parser.Field) ([]Field, error) {
	var fields []Field

	for _, parsedField := range parsed {
		converted, ok := Convert(source, buildConf, parsedField)
		if !ok {
			return nil, fmt.Errorf("could not convert field %s of %s", parsedField.Name(), owner)
		}

		fields = append(fields, converted)
	}

	return fields, nil
}

func NewDef(source *parser.Output, buildConf *BuildConfig) (*Def, error) {
	var def Def

	for _, node := range source.Nodes {
		dbNode := &NodeTable{
			Name:       node.Name,
			Changefeed: node.Changefeed,
			Source:     node,
		}

		fields, err := convertFields(source, buildConf, node.Name, node.Fields)
		if err != nil {
			return nil, err
		}

		dbNode.Fields = fields

		def.Nodes = append(def.Nodes, dbNode)
	}

	for _, union := range source.Unions {
		dbUnion := &UnionTable{
			Name:   union.Name,
			Source: union,
		}

		for _, member := range union.Members {
			node := findNodeTable(def.Nodes, member)
			if node == nil {
				return nil, fmt.Errorf("union %s references unknown node %s", union.Name, member)
			}
			dbUnion.Members = append(dbUnion.Members, node)
		}

		def.Unions = append(def.Unions, dbUnion)
	}

	for _, edge := range source.Edges {
		dbEdge := &EdgeTable{
			Name:       edge.Name,
			Changefeed: edge.Changefeed,
			Source:     edge,
		}

		inField, ok := edgeEnd(source, buildConf, edge.In)
		if !ok {
			return nil, fmt.Errorf("could not convert in field: %v", edge.In)
		}
		dbEdge.In = inField

		outField, ok := edgeEnd(source, buildConf, edge.Out)
		if !ok {
			return nil, fmt.Errorf("could not convert out field: %v", edge.Out)
		}
		dbEdge.Out = outField

		fields, err := convertFields(source, buildConf, edge.Name, edge.Fields)
		if err != nil {
			return nil, err
		}

		dbEdge.Fields = fields

		def.Edges = append(def.Edges, dbEdge)
	}

	for _, view := range source.Views {
		dbView := NewViewTable(view.Name)

		fields, err := convertFields(source, buildConf, view.Name, view.Fields)
		if err != nil {
			return nil, err
		}

		dbView.Fields = fields

		def.Views = append(def.Views, dbView)
	}

	for _, sink := range source.Sinks {
		dbSink := NewSinkTable(sink.Name)

		fields, err := convertFields(source, buildConf, sink.Name, sink.Fields)
		if err != nil {
			return nil, err
		}

		dbSink.Fields = fields

		def.Sinks = append(def.Sinks, dbSink)
	}

	for _, fragment := range source.Fragments {
		parent := findNodeTable(def.Nodes, fragment.Parent)
		if parent == nil {
			return nil, fmt.Errorf("fragment %s references unknown node %s", fragment.Name, fragment.Parent)
		}

		dbFragment := &FragmentTable{
			Name:   fragment.Name,
			Parent: parent,
		}

		fields, err := convertFields(source, buildConf, fragment.Name, fragment.Fields)
		if err != nil {
			return nil, err
		}

		dbFragment.Fields = fields

		def.Fragments = append(def.Fragments, dbFragment)
	}

	for _, dbNode := range def.Nodes {
		for _, f := range dbNode.Fields {
			if cid, ok := f.(*ComplexID); ok && cid.element != nil {
				def.Objects = append(def.Objects, &DatabaseObject{
					Name:           cid.element.NameGo(),
					Fields:         cid.element.GetFields(),
					IsArrayIndexed: cid.source.Kind == parser.IDTypeArray,
				})
			}
		}
	}

	for _, str := range source.Structs {
		dbObject := &DatabaseObject{
			Name: str.Name,
		}

		fields, err := convertFields(source, buildConf, str.Name, str.Fields)
		if err != nil {
			return nil, err
		}

		dbObject.Fields = fields

		def.Objects = append(def.Objects, dbObject)
	}

	return &def, nil
}

// edgeEnd converts the in or out field of an edge, which points to either a
// single node or a union of nodes.
func edgeEnd(source *parser.Output, conf *BuildConfig, f parser.Field) (EdgeEnd, bool) {
	converted, ok := Convert(source, conf, f)
	if !ok {
		return nil, false
	}

	end, ok := converted.(EdgeEnd)

	return end, ok
}

// buildUnionTable resolves a union by name, with a table for each of its
// members. The member tables hold no fields, as a union is only ever used to
// reference records, never to describe them.
func buildUnionTable(source *parser.Output, name string) *UnionTable {
	var union *parser.Union

	for _, elem := range source.Unions {
		if elem.Name == name {
			union = elem
			break
		}
	}

	if union == nil {
		return nil
	}

	table := &UnionTable{Name: union.Name, Source: union}

	for _, member := range union.Members {
		node := &NodeTable{Name: member}

		for _, elem := range source.Nodes {
			if elem.Name == member {
				node.Source = elem
				break
			}
		}

		table.Members = append(table.Members, node)
	}

	return table
}

func findNodeTable(nodes []*NodeTable, name string) *NodeTable {
	for _, node := range nodes {
		if node.NameGo() == name {
			return node
		}
	}
	return nil
}

func Convert(source *parser.Output, conf *BuildConfig, field parser.Field) (Field, bool) {
	base := &baseField{BuildConfig: conf, source: field, lenFunc: "string::len"}

	if _, isSlice := field.(*parser.FieldSlice); isSlice {
		base.lenFunc = "array::len"
	}

	switch f := field.(type) {

	case *parser.FieldID:
		{
			return &ID{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldString:
		{
			return &String{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldNumeric:
		{
			return &Numeric{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldBool:
		{
			return &Bool{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldByte:
		{
			return &Byte{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldTime:
		{
			return &Time{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldDuration:
		{
			return &Duration{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldMonth:
		{
			return &CalendarUnit{
				baseField: base,
				typeName:  "Month",
				minValue:  1,
				maxValue:  12,
			}, true
		}

	case *parser.FieldWeekday:
		{
			return &CalendarUnit{
				baseField: base,
				typeName:  "Weekday",
				minValue:  0,
				maxValue:  6,
			}, true
		}

	case *parser.FieldUUID:
		{
			return &UUID{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldGeometry:
		{
			return &Geometry{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldURL:
		{
			return &URL{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldPassword:
		{
			return &Password{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldEmail:
		{
			return &ValidatedString{
				baseField: base,
				typeName:  "Email",
				validator: "string::is_email",
			}, true
		}

	case *parser.FieldSemVer:
		{
			return &ValidatedString{
				baseField: base,
				typeName:  "SemVer",
				validator: "string::is_semver",
			}, true
		}

	case *parser.FieldEnum:
		{
			var values []string
			for _, val := range source.EnumValues {
				if val.Enum == f.Typ {
					values = append(values, val.Value)
				}
			}

			sort.Strings(values)

			return &Enum{
				baseField: base,
				source:    f,
				model:     EnumModel(f.Typ),
				values:    values,
			}, true
		}

	case *parser.FieldStruct:
		{
			var object *parser.Struct
			for _, elem := range source.Structs {
				if elem.Name == f.Struct {
					object = elem
					break
				}
			}

			if object == nil {
				return nil, false // TODO: anonymous struct type not supported // return error msg!
			}

			var fields []Field
			for _, field := range object.Fields {
				fld, ok := Convert(source, conf, field)
				if !ok {
					return nil, false
				}
				fields = append(fields, fld)
			}

			return &Struct{
				baseField: base,
				source:    f,
				element: &NodeTable{
					Name:   f.Struct,
					Fields: fields,
				}, // TODO: struct not a NodeTable?!
			}, true
		}

	case *parser.FieldNode:
		{
			// Find the source node to get its properties (like SoftDelete)
			var sourceNode *parser.Node
			for _, node := range source.Nodes {
				if node.Name == f.Node {
					sourceNode = node
					break
				}
			}

			return &Node{
				baseField: base,
				source:    f,
				table: &NodeTable{
					Name:   f.Node,
					Fields: nil, // TODO: needed? -> node.Fields
					Source: sourceNode,
				},
			}, true
		}

	case *parser.FieldUnion:
		{
			union := buildUnionTable(source, f.Union)
			if union == nil {
				return nil, false
			}

			return &Union{
				baseField: base,
				source:    f,
				union:     union,
			}, true
		}

	case *parser.FieldEdge:
		{
			var edge *parser.Edge
			for _, elem := range source.Edges {
				if elem.Name == f.Edge {
					edge = elem
					break
				}
			}

			in, ok := edgeEnd(source, conf, edge.In)
			if !ok {
				return nil, false
			}

			out, ok := edgeEnd(source, conf, edge.Out)
			if !ok {
				return nil, false
			}

			var fields []Field
			for _, field := range edge.Fields {
				fld, ok := Convert(source, conf, field)
				if !ok {
					return nil, false
				}
				fields = append(fields, fld)
			}

			return &Edge{
				baseField: base,
				source:    f,
				table: &EdgeTable{
					Name:   f.Edge,
					In:     in,
					Out:    out,
					Fields: fields,
					Source: edge,
				},
			}, true
		}

	case *parser.FieldSlice:
		{
			element, ok := Convert(source, conf, f.Field)
			if !ok {
				return nil, false
			}

			return &Slice{
				baseField: base,
				source:    f,
				element:   element,
			}, true
		}

	case *parser.FieldVersion:
		{
			return &Version{
				baseField: base,
				source:    f,
			}, true
		}

	case *parser.FieldComplexID:
		{
			var fields []Field
			var parts []idPart
			for _, sf := range f.Fields {
				fld, ok := Convert(source, conf, sf.Field)
				if !ok {
					continue
				}
				parts = append(parts, idPart{dbName: sf.DBName, dbType: idPartType(fld)})
				if _, ok := sf.Field.(*parser.FieldNode); ok {
					continue
				}
				fields = append(fields, fld)
			}

			cid := &ComplexID{baseField: base, source: f, parts: parts}
			if len(fields) > 0 {
				cid.element = &NodeTable{Name: f.StructName, Fields: fields}
			}
			return cid, true
		}
	}

	return nil, false
}
