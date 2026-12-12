//go:build embed

package lib

// Comparable is a filter with comparison operations.
// M is the type of the model this filter is for.
// T is the type of the field this filter is for.
// F is the filter for the field type.
type Comparable[M any, T any, F field[M]] struct {
	Key[M]
	conv     func(T) any
	optional bool
}

func NewComparable[M, T any, F field[M]](key Key[M]) *Comparable[M, T, F] {
	return NewComparableConv[M, T, F](key, nil)
}

func NewComparableConv[M, T any, F field[M]](key Key[M], conv func(T) any) *Comparable[M, T, F] {
	return &Comparable[M, T, F]{Key: key, conv: conv}
}

// markOptional declares the field optional, i.e. it may be unset.
func (c *Comparable[M, T, F]) markOptional() {
	c.optional = true
}

func (c *Comparable[M, T, F]) LessThan(val T) Filter[M] {
	if c.conv != nil {
		return c.below(OpLessThan, c.conv(val))
	}

	return c.below(OpLessThan, val)
}

func (c *Comparable[M, T, F]) LessThanEqual(val T) Filter[M] {
	if c.conv != nil {
		return c.below(OpLessThanEqual, c.conv(val))
	}

	return c.below(OpLessThanEqual, val)
}

// below builds a "less than" comparison. As SurrealDB sorts NONE and NULL
// before every value, an unset optional field would match it, so it is
// excluded explicitly. GreaterThan needs no such guard.
func (c *Comparable[M, T, F]) below(op Operator, val any) Filter[M] {
	if c.optional {
		return c.opIfSet(op, val)
	}

	return c.op(op, val)
}

func (c *Comparable[M, T, F]) GreaterThan(val T) Filter[M] {
	if c.conv != nil {
		return c.op(OpGreaterThan, c.conv(val))
	}

	return c.op(OpGreaterThan, val)
}

func (c *Comparable[M, T, F]) GreaterThanEqual(val T) Filter[M] {
	if c.conv != nil {
		return c.op(OpGreaterThanEqual, c.conv(val))
	}

	return c.op(OpGreaterThanEqual, val)
}

func (c *Comparable[M, T, F]) Between(from, to T) *BetweenFilter[M, T] {
	var fromVal, toVal any

	if c.conv != nil {
		fromVal = c.conv(from)
		toVal = c.conv(to)
	} else {
		fromVal = from
		toVal = to
	}

	return newBetweenFilter[M, T](c.Key, fromVal, toVal)
}
