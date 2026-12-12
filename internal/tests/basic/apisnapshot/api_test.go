// Package apisnapshot guards the public API of the generated code. Any change
// to it, wanted or not, shows up as a diff of testdata/api.txt, so it can be
// reviewed like any other change. After an intended change, update the
// snapshot with:
//
//	go test ./apisnapshot -update
package apisnapshot

import (
	"cmp"
	"go/importer"
	"go/token"
	"go/types"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gotest.tools/v3/golden"
)

const (
	generatedDir    = "../gen/som"
	generatedImport = "som.test/gen/som"
)

// The API of the generated code is everything exported by its public
// packages, plus every generated type that can be reached from there, e.g.
// through the type of an exported field or the result of an exported method.
// Such a type is part of the API even if it is unexported or lives in an
// internal package: the per-model filters, for example, are values of
// unexported types whose methods are as public as any other.
func TestPublicAPI(t *testing.T) {
	packagePaths, err := publicPackages()
	if err != nil {
		t.Fatalf("could not list the generated packages: %v", err)
	}

	sourceImporter := importer.ForCompiler(token.NewFileSet(), "source", nil)

	packages := make([]*types.Package, 0, len(packagePaths))

	for _, packagePath := range packagePaths {
		pkg, err := sourceImporter.Import(packagePath)
		if err != nil {
			t.Fatalf("could not type-check %s: %v", packagePath, err)
		}

		packages = append(packages, pkg)
	}

	reached := reachableTypes(packages)

	var snapshot strings.Builder

	for _, pkg := range packages {
		writeSection(&snapshot, pkg.Path(), describePublicPackage(pkg, reached))
	}

	for _, pkg := range otherPackages(reached, packages) {
		writeSection(&snapshot, pkg.Path()+" (reachable types only)", describeReachedTypes(pkg, reached))
	}

	golden.Assert(t, snapshot.String(), "api.txt")
}

func writeSection(snapshot *strings.Builder, title string, declarations [][]string) {
	snapshot.WriteString("package ")
	snapshot.WriteString(title)
	snapshot.WriteString("\n\n")

	for _, declaration := range declarations {
		snapshot.WriteString(strings.Join(declaration, "\n"))
		snapshot.WriteString("\n\n")
	}
}

// publicPackages lists the import paths of the generated packages that users
// can import, i.e. all but the internal ones.
func publicPackages() ([]string, error) {
	var packagePaths []string

	err := filepath.WalkDir(generatedDir, func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() && entry.Name() == "internal" {
			return filepath.SkipDir
		}

		if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
			return nil
		}

		relative, err := filepath.Rel(generatedDir, filepath.Dir(filePath))
		if err != nil {
			return err
		}

		packagePaths = append(packagePaths, path.Join(generatedImport, filepath.ToSlash(relative)))

		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.Sort(packagePaths)

	return slices.Compact(packagePaths), nil
}

// describePublicPackage describes the API of a public package, one group of
// lines per declaration, in the order of their names.
func describePublicPackage(pkg *types.Package, reached map[*types.TypeName]bool) [][]string {
	qualifier := packageName(pkg)

	var declarations [][]string

	for _, name := range pkg.Scope().Names() {
		var lines []string

		switch object := pkg.Scope().Lookup(name).(type) {
		case *types.TypeName:
			if object.Exported() || reached[object] {
				lines = describeType(object, qualifier)
			}

		case *types.Const:
			if object.Exported() {
				lines = []string{types.ObjectString(object, qualifier) + " = " + object.Val().ExactString()}
			}

		default:
			if object.Exported() {
				lines = []string{types.ObjectString(object, qualifier)}
			}
		}

		if len(lines) > 0 {
			declarations = append(declarations, lines)
		}
	}

	return declarations
}

// describeReachedTypes describes the types of pkg that can be reached from
// the public packages, which are the only part of it that is API.
func describeReachedTypes(pkg *types.Package, reached map[*types.TypeName]bool) [][]string {
	qualifier := packageName(pkg)

	var declarations [][]string

	for _, name := range pkg.Scope().Names() {
		typeName, isType := pkg.Scope().Lookup(name).(*types.TypeName)
		if isType && reached[typeName] {
			declarations = append(declarations, describeType(typeName, qualifier))
		}
	}

	return declarations
}

// otherPackages returns the generated packages, other than the public ones,
// that reached types live in.
func otherPackages(reached map[*types.TypeName]bool, public []*types.Package) []*types.Package {
	var others []*types.Package

	for typeName := range reached {
		pkg := typeName.Pkg()
		if !slices.Contains(public, pkg) && !slices.Contains(others, pkg) {
			others = append(others, pkg)
		}
	}

	slices.SortFunc(others, func(left, right *types.Package) int {
		return cmp.Compare(left.Path(), right.Path())
	})

	return others
}

func describeType(typeName *types.TypeName, qualifier types.Qualifier) []string {
	lines := []string{describeTypeHeader(typeName, qualifier)}

	named, isNamed := typeName.Type().(*types.Named)
	if typeName.IsAlias() || !isNamed {
		return lines
	}

	members := describeMembers(typeName, named, qualifier)

	for method := range named.Methods() {
		if method.Exported() {
			members = append(members, types.ObjectString(method, qualifier))
		}
	}

	slices.Sort(members)

	return append(lines, members...)
}

// describeTypeHeader names the type and its kind, but leaves out the parts of
// a struct or interface, which get lines of their own.
func describeTypeHeader(typeName *types.TypeName, qualifier types.Qualifier) string {
	if typeName.IsAlias() {
		return types.ObjectString(typeName, qualifier)
	}

	header := "type " + typeName.Name() + typeParameters(typeName, qualifier)

	switch underlying := typeName.Type().Underlying().(type) {
	case *types.Struct:
		return header + " struct"

	case *types.Interface:
		return header + " interface"

	default:
		return header + " " + types.TypeString(underlying, qualifier)
	}
}

func typeParameters(typeName *types.TypeName, qualifier types.Qualifier) string {
	named, isNamed := typeName.Type().(*types.Named)
	if !isNamed || named.TypeParams().Len() == 0 {
		return ""
	}

	parameters := make([]string, 0, named.TypeParams().Len())

	for parameter := range named.TypeParams().TypeParams() {
		parameters = append(parameters, parameter.Obj().Name()+" "+types.TypeString(parameter.Constraint(), qualifier))
	}

	return "[" + strings.Join(parameters, ", ") + "]"
}

// describeMembers lists the exported and embedded fields of a struct, and the
// exported methods and embedded types of an interface. Embedded fields count
// even if unexported, as they promote their exported methods.
func describeMembers(typeName *types.TypeName, named *types.Named, qualifier types.Qualifier) []string {
	var lines []string

	switch underlying := named.Underlying().(type) {
	case *types.Struct:
		for field := range underlying.Fields() {
			switch {
			case field.Embedded():
				lines = append(lines, "embed "+typeName.Name()+" "+types.TypeString(field.Type(), qualifier))

			case field.Exported():
				lines = append(lines, "field "+typeName.Name()+"."+field.Name()+" "+types.TypeString(field.Type(), qualifier))
			}
		}

	case *types.Interface:
		for method := range underlying.ExplicitMethods() {
			if method.Exported() {
				signature := strings.TrimPrefix(types.TypeString(method.Type(), qualifier), "func")
				lines = append(lines, "method "+typeName.Name()+"."+method.Name()+signature)
			}
		}

		for embedded := range underlying.EmbeddedTypes() {
			lines = append(lines, "embed "+typeName.Name()+" "+types.TypeString(embedded, qualifier))
		}
	}

	return lines
}

// packageName qualifies the types of other packages by their name only,
// which keeps the lines short, and those of pkg not at all.
func packageName(pkg *types.Package) types.Qualifier {
	return func(other *types.Package) string {
		if other == pkg {
			return ""
		}

		return other.Name()
	}
}
