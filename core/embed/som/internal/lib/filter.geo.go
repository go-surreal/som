//go:build embed

package lib

// Geo is a base filter for geometry types with spatial operations.
// T is the type of the field, G any geometry of the same library it can be
// compared with spatially, like a polygon a point is inside of.
type Geo[M, T, G any] struct {
	*Base[M, T, *Geo[M, T, G]]

	geometry func(G) any
}

func NewGeo[M, T, G any](key Key[M], conv func(T) any, geometry func(G) any) *Geo[M, T, G] {
	return &Geo[M, T, G]{
		Base:     NewBaseConv[M, T, *Geo[M, T, G]](key, conv),
		geometry: geometry,
	}
}

// Contains checks if this geometry contains the other geometry.
func (g *Geo[M, T, G]) Contains(other G) Filter[M] {
	return g.Key.op(OpContains, g.geometry(other))
}

// Inside checks if this geometry is inside the other geometry.
func (g *Geo[M, T, G]) Inside(other G) Filter[M] {
	return g.Key.op(OpIn, g.geometry(other))
}

// Outside checks if this geometry is outside the other geometry.
func (g *Geo[M, T, G]) Outside(other G) Filter[M] {
	return g.Key.op(OpGeoOutside, g.geometry(other))
}

// Intersects checks if this geometry intersects with the other geometry.
func (g *Geo[M, T, G]) Intersects(other G) Filter[M] {
	return g.Key.op(OpGeoIntersects, g.geometry(other))
}

// GeoPtr is a pointer version of Geo that adds nil checks.
type GeoPtr[M, T, G any] struct {
	*Geo[M, T, G]
	*Nillable[M]
}

func NewGeoPtr[M, T, G any](key Key[M], newGeo func(Key[M]) *Geo[M, T, G]) *GeoPtr[M, T, G] {
	key = optional(key)

	return &GeoPtr[M, T, G]{
		Geo:      newGeo(key),
		Nillable: NewNillable[M](key),
	}
}

// GeoOf returns the constructor of a geometry filter that converts its values
// with the given functions before they are sent to the database: conv for
// values of the field type, geometry for the operands of spatial operations.
func GeoOf[M, T, G any](conv func(T) any, geometry func(G) any) func(Key[M]) *Geo[M, T, G] {
	return func(key Key[M]) *Geo[M, T, G] {
		return NewGeo(key, conv, geometry)
	}
}

// GeoPtrOf is the pointer version of GeoOf.
func GeoPtrOf[M, T, G any](conv func(T) any, geometry func(G) any) func(Key[M]) *GeoPtr[M, T, G] {
	return func(key Key[M]) *GeoPtr[M, T, G] {
		return NewGeoPtr(key, GeoOf[M](conv, geometry))
	}
}
