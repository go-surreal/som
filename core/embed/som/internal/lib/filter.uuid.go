//go:build embed

package lib

// UUID is a filter for a UUID of type U, which conv turns into the value sent
// to the database.
type UUID[M, U any] struct {
	*Base[M, U, *UUID[M, U]]
}

func NewUUID[M, U any](key Key[M], conv func(U) any) *UUID[M, U] {
	return &UUID[M, U]{
		Base: NewBaseConv[M, U, *UUID[M, U]](key, conv),
	}
}

type UUIDPtr[M, U any] struct {
	*UUID[M, U]
	*Nillable[M]
}

func NewUUIDPtr[M, U any](key Key[M], newUUID func(Key[M]) *UUID[M, U]) *UUIDPtr[M, U] {
	key = optional(key)

	return &UUIDPtr[M, U]{
		UUID:     newUUID(key),
		Nillable: NewNillable[M](key),
	}
}
