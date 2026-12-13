//go:build embed

package lib

// Geo is a base filter for geometry types with spatial operations.
type Geo[M, T any] struct {
	*Base[M, T, *Geo[M, T]]
}

func NewGeo[M, T any](key Key[M], conv func(T) any) *Geo[M, T] {
	return &Geo[M, T]{
		Base: NewBaseConv[M, T, *Geo[M, T]](key, conv),
	}
}

// Contains checks if this geometry contains the other geometry.
func (g *Geo[M, T]) Contains(other T) Filter[M] {
	if g.conv != nil {
		return g.Key.op(OpContains, g.conv(other))
	}
	return g.Key.op(OpContains, other)
}

// Inside checks if this geometry is inside the other geometry.
func (g *Geo[M, T]) Inside(other T) Filter[M] {
	if g.conv != nil {
		return g.Key.op(OpIn, g.conv(other))
	}
	return g.Key.op(OpIn, other)
}

// Outside checks if this geometry is outside the other geometry.
func (g *Geo[M, T]) Outside(other T) Filter[M] {
	if g.conv != nil {
		return g.Key.op(OpGeoOutside, g.conv(other))
	}
	return g.Key.op(OpGeoOutside, other)
}

// Intersects checks if this geometry intersects with the other geometry.
func (g *Geo[M, T]) Intersects(other T) Filter[M] {
	if g.conv != nil {
		return g.Key.op(OpGeoIntersects, g.conv(other))
	}
	return g.Key.op(OpGeoIntersects, other)
}

// GeoPtr is a pointer version of Geo that adds nil checks.
type GeoPtr[M, T any] struct {
	*Geo[M, T]
	*Nillable[M]
}

func NewGeoPtr[M, T any](key Key[M], newGeo func(Key[M]) *Geo[M, T]) *GeoPtr[M, T] {
	key = optional(key)

	return &GeoPtr[M, T]{
		Geo:      newGeo(key),
		Nillable: NewNillable[M](key),
	}
}

// GeoOf returns the constructor of a geometry filter that converts its values
// with the given function before they are sent to the database.
func GeoOf[M, T any](conv func(T) any) func(Key[M]) *Geo[M, T] {
	return func(key Key[M]) *Geo[M, T] {
		return NewGeo(key, conv)
	}
}

// GeoPtrOf is the pointer version of GeoOf.
func GeoPtrOf[M, T any](conv func(T) any) func(Key[M]) *GeoPtr[M, T] {
	return func(key Key[M]) *GeoPtr[M, T] {
		return NewGeoPtr(key, GeoOf[M](conv))
	}
}
