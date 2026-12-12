//go:build embed

package lib

import (
	"slices"
	"strconv"
	"strings"
)

type RawKeyPart func(ctx *context) string

func (p RawKeyPart) render(ctx *context) string {
	return p(ctx)
}

type FixedKeyPart string

func (p FixedKeyPart) render(_ *context) string {
	return string(p)
}

func NewFixedKey[M any](val string) Key[M] {
	return Key[M]{
		FixedKeyPart(val),
	}
}

type VarKeyPart struct {
	val any
}

func (p VarKeyPart) render(ctx *context) string {
	return ctx.asVar(p.val)
}

func NewVarKey[M any](val any) Key[M] {
	return Key[M]{
		VarKeyPart{val},
	}
}

type KeyPart interface {
	render(ctx *context) string
}

// optionalKeyPart marks the key of an optional field, i.e. one that may be
// unset. It renders nothing.
type optionalKeyPart struct{}

func (optionalKeyPart) render(_ *context) string {
	return ""
}

// optional marks the key of an optional field. The key is clipped first, so
// that the marker never lands in a backing array shared with another key.
func optional[M any](key Key[M]) Key[M] {
	return append(slices.Clip(key), optionalKeyPart{})
}

// isOptional reports whether the key belongs to an optional field. A key
// derived from it, e.g. by a function call, is not optional itself.
func (k Key[M]) isOptional() bool {
	if len(k) == 0 {
		return false
	}

	_, isMarker := k[len(k)-1].(optionalKeyPart)

	return isMarker
}

// derivedKeyPart lists the optional fields that a derived key, e.g. the
// result of a function, is computed from. It renders nothing.
type derivedKeyPart[M any] struct {
	sources []Key[M]
}

func (derivedKeyPart[M]) render(_ *context) string {
	return ""
}

// derived marks key as computed from the optional fields among the given
// keys, including those that they are derived from in turn.
func derived[M any](key Key[M], from ...Key[M]) Key[M] {
	var sources []Key[M]

	for _, origin := range from {
		switch {
		case origin.isOptional():
			sources = append(sources, origin)

		default:
			sources = append(sources, origin.derivedFrom()...)
		}
	}

	if len(sources) == 0 {
		return key
	}

	return append(slices.Clip(key), derivedKeyPart[M]{sources: sources})
}

// derivedFrom returns the optional fields that the key is computed from.
func (k Key[M]) derivedFrom() []Key[M] {
	if len(k) == 0 {
		return nil
	}

	part, isDerived := k[len(k)-1].(derivedKeyPart[M])
	if !isDerived {
		return nil
	}

	return part.sources
}

// guardSources puts the checks that the optional fields the keys are derived
// from are set in front of condition. A function fails on an unset value, but
// SurrealDB stops evaluating AND at its first false operand, so the checks
// keep the function from ever seeing one. Like a comparison of an unset field,
// the condition then never matches.
func guardSources[M any](ctx *context, condition string, keys ...Key[M]) string {
	var guards []string

	for _, key := range keys {
		for _, source := range key.derivedFrom() {
			guard := isSet(strings.TrimPrefix(source.render(ctx), "."))

			if !slices.Contains(guards, guard) {
				guards = append(guards, guard)
			}
		}
	}

	if len(guards) == 0 {
		return condition
	}

	return "(" + strings.Join(guards, " AND ") + " AND " + condition + ")"
}

type BaseKeyPart[T any] struct {
	name      string
	separator string
	filters   []Filter[T]
}

func (p BaseKeyPart[T]) render(ctx *context) string {
	where := ""

	if len(p.filters) > 0 {
		var t T
		where = "[WHERE " + All[T](p.filters).build(ctx, t) + "]"
	}

	return p.separator + p.name + where
}

type FuncKeyPart[M any] struct {
	key    Key[M]
	fn     string
	params []any
}

func (p FuncKeyPart[M]) render(ctx *context) string {
	var mappedParams []string

	for _, param := range p.params {
		mappedParams = append(mappedParams, ctx.asVar(param))
	}

	paramString := strings.Join(mappedParams, ",")

	if paramString != "" {
		paramString = ", " + paramString
	}

	return p.fn + "(" + strings.TrimPrefix(p.key.render(ctx), ".") + paramString + ")"
}

type FuncKeyPart_[M any] struct {
	key    Key[M]
	fn     string
	params []Key[M]
}

func (p FuncKeyPart_[M]) render(ctx *context) string {
	var mappedParams []string

	for _, param := range p.params {
		mappedParams = append(mappedParams, param.render(ctx))
	}

	paramString := strings.Join(mappedParams, ",")

	if paramString != "" {
		paramString = ", " + paramString
	}

	return p.fn + "(" + strings.TrimPrefix(p.key.render(ctx), ".") + paramString + ")"
}

type Key[M any] []KeyPart

func NewKey[T any]() Key[T] {
	return Key[T]{}
}

func (k Key[M]) key() Key[M] {
	return k
}

//go:noinline
func (k Key[M]) fn(fn string, params ...any) Key[M] {
	return derived(Key[M]{
		FuncKeyPart[M]{
			key:    slices.Clone(k),
			fn:     fn,
			params: params,
		},
	}, k)
}

//go:noinline
func (k Key[M]) fn_(fn string, params ...Key[M]) Key[M] {
	return derived(Key[M]{
		FuncKeyPart_[M]{
			key:    slices.Clone(k),
			fn:     fn,
			params: params,
		},
	}, append([]Key[M]{k}, params...)...)
}

// The key builders below are deliberately kept out of line. Inlined, each of
// them is re-emitted at every call site -- including the closures they return
// -- and the generated filter package has thousands of call sites. Measured on
// internal/tests/basic: the object file drops from 400 MB to 233 MB and the
// compile from 60s to 24s of CPU. Query building itself is unaffected (one
// extra call per part, benchmarked at no measurable difference).
//
//go:noinline
func (k Key[M]) calc(op Operator, val any) Key[M] {
	return derived(Key[M]{
		RawKeyPart(func(ctx *context) string {
			return "(" +
				strings.TrimPrefix(k.render(ctx), ".") +
				" " +
				string(op) +
				" " +
				ctx.asVar(val) +
				")"
		}),
	}, k)
}

//go:noinline
func (k Key[M]) calc_(op Operator, key Key[M]) Key[M] {
	return derived(Key[M]{
		RawKeyPart(func(ctx *context) string {
			return "(" +
				strings.TrimPrefix(k.render(ctx), ".") +
				" " +
				string(op) +
				" " +
				strings.TrimPrefix(key.render(ctx), ".") +
				")"
		}),
	}, k, key)
}

//go:noinline
func (k Key[M]) prefix(op Operator) Key[M] {
	return derived(Key[M]{
		RawKeyPart(func(ctx *context) string {
			return string(op) + strings.TrimPrefix(k.render(ctx), ".")
		}),
	}, k)
}

//go:noinline
func (k Key[M]) op(op Operator, val any) Filter[M] {
	return filter[M](
		func(ctx *context, _ M) string {
			condition := strings.TrimPrefix(k.render(ctx), ".") +
				" " +
				string(op) +
				" " +
				ctx.asVar(val)

			return guardSources(ctx, condition, k)
		},
	)
}

// opIfSet builds a comparison that never matches an unset (NONE/NULL)
// field. In SurrealDB "NONE != value" and "NONE ∉ set" are true, and as NONE
// and NULL sort before every value, so is "NONE < value". For required
// fields the guard is always true and thus a no-op.
//
//go:noinline
func (k Key[M]) opIfSet(op Operator, val any) Filter[M] {
	return filter[M](
		func(ctx *context, _ M) string {
			field := strings.TrimPrefix(k.render(ctx), ".")

			condition := "(" + field + " " + string(op) + " " + ctx.asVar(val) + " AND " + isSet(field) + ")"

			return guardSources(ctx, condition, k)
		},
	)
}

//go:noinline
func (k Key[M]) op_(op Operator, key Key[M]) Filter[M] {
	return filter[M](
		func(ctx *context, _ M) string {
			condition := strings.TrimPrefix(k.render(ctx), ".") +
				" " +
				string(op) +
				" " +
				strings.TrimPrefix(key.render(ctx), ".")

			return guardSources(ctx, condition, k, key)
		},
	)
}

// compare_ builds a comparison of two fields that never matches if one of
// them is optional and unset. As SurrealDB sorts NONE and NULL before every
// value and treats "NONE = NONE" as true, a bare comparison would match.
//
//go:noinline
func (k Key[M]) compare_(op Operator, other Key[M]) Filter[M] {
	return filter[M](
		func(ctx *context, _ M) string {
			field := strings.TrimPrefix(k.render(ctx), ".")
			otherField := strings.TrimPrefix(other.render(ctx), ".")

			comparison := field + " " + string(op) + " " + otherField

			var guards []string

			if k.isOptional() {
				guards = append(guards, isSet(field))
			}

			if other.isOptional() && otherField != field {
				guards = append(guards, isSet(otherField))
			}

			if len(guards) > 0 {
				comparison = "(" + comparison + " AND " + strings.Join(guards, " AND ") + ")"
			}

			return guardSources(ctx, comparison, k, other)
		},
	)
}

// isSet renders the condition that a field is neither NONE nor NULL.
func isSet(field string) string {
	return field + " != NONE AND " + field + " != NULL"
}

func (k Key[M]) render(ctx *context) string {
	var statement string

	for _, part := range k {
		statement += part.render(ctx)
	}

	return statement
}

func Index[T any](k Key[T], idx int) Key[T] {
	return append(k, RawKeyPart(func(_ *context) string {
		return "[" + strconv.Itoa(idx) + "]"
	}))
}

func Field[T any](k Key[T], name string) Key[T] {
	return append(k, BaseKeyPart[T]{
		name:      name,
		separator: ".",
	})
}

func Node[T, S any](k Key[T], name string, filters []Filter[S]) Key[T] {
	return append(k, BaseKeyPart[S]{
		name:      name,
		separator: ".",
		filters:   filters,
	})
}

func StructField[T, S any](k Key[T], name string, filters []Filter[S]) Key[T] {
	return append(k, BaseKeyPart[S]{
		name:      name,
		separator: ".",
		filters:   filters,
	})
}

func EdgeIn[T, S any](k Key[T], name string, filters []Filter[S]) Key[T] {
	return append(k, BaseKeyPart[S]{
		name:      name,
		separator: "->",
		filters:   filters,
	})
}

func EdgeOut[T, S any](key Key[T], name string, filters []Filter[S]) Key[T] {
	return append(key, BaseKeyPart[S]{
		name:      name,
		separator: "<-",
		filters:   filters,
	})
}

func Fn[T any](k Key[T], fn string) Key[T] {
	return k.fn(fn)
}
