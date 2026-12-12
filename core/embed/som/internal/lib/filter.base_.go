//go:build embed

package lib

type field[M any] interface {
	key() Key[M]
}

// sliceField is a slice filter over elements of type T that are themselves
// filtered by S.
//
// It is an interface rather than a *Slice[M, T, S] type parameter on Base on
// purpose: as a type argument, Slice has to be instantiated for every field
// type of every model, which pulls its whole method set into the generated
// filter package each time. That made the package take minutes and gigabytes
// of memory to compile. Matching on the two witness methods accepts exactly
// the same set of types without instantiating Slice.
type sliceField[M, T, S any] interface {
	field[M]
	valueType() []T
	elemFilter() S
}

func (b *Base[M, T, S]) Equal_(f field[M]) Filter[M] {
	return b.compare_(OpEqual, f.key())
}

func (b *Base[M, T, S]) NotEqual_(f field[M]) Filter[M] {
	return b.compare_(OpNotEqual, f.key())
}

func (b *Base[M, T, S]) In_(field sliceField[M, T, S]) Filter[M] {
	return b.compare_(OpIn, field.key())
}

func (b *Base[M, T, S]) NotIn_(field sliceField[M, T, S]) Filter[M] {
	return b.compare_(OpNotIn, field.key())
}
