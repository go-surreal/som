//go:build embed

package lib

// Ordered is a filter for a value type T with an order, like time.Month.
type Ordered[M, T any] struct {
	*Base[M, T, *Ordered[M, T]]
	*Comparable[M, T, *Ordered[M, T]]
}

func NewOrdered[M, T any](key Key[M]) *Ordered[M, T] {
	return &Ordered[M, T]{
		Base:       NewBase[M, T, *Ordered[M, T]](key),
		Comparable: NewComparable[M, T, *Ordered[M, T]](key),
	}
}

type OrderedPtr[M, T any] struct {
	*Ordered[M, T]
	*Nillable[M]
}

func (o *Ordered[M, T]) key() Key[M] {
	return o.Base.key()
}

func NewOrderedPtr[M, T any](key Key[M]) *OrderedPtr[M, T] {
	key = optional(key)

	return &OrderedPtr[M, T]{
		Ordered:  NewOrdered[M, T](key),
		Nillable: NewNillable[M](key),
	}
}
