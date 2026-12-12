//go:build embed

package lib

import "strings"

type BetweenFilter[M, T any] struct {
	key      Key[M]
	from     any
	to       any
	exclFrom bool
	exclTo   bool
}

func newBetweenFilter[M, T any](key Key[M], from, to any) *BetweenFilter[M, T] {
	return &BetweenFilter[M, T]{
		key:  key,
		from: from,
		to:   to,
	}
}

func (r *BetweenFilter[M, T]) FromExclusive() *BetweenFilter[M, T] {
	r.exclFrom = true
	return r
}

func (r *BetweenFilter[M, T]) ToExclusive() *BetweenFilter[M, T] {
	r.exclTo = true
	return r
}

func (r *BetweenFilter[M, T]) BothExclusive() *BetweenFilter[M, T] {
	r.exclFrom = true
	r.exclTo = true
	return r
}

//nolint:unused
func (r *BetweenFilter[M, T]) build(ctx *context, _ M) string {
	fromVar := ctx.asVar(r.from)
	toVar := ctx.asVar(r.to)

	var rangeOp string
	if r.exclFrom {
		rangeOp = ">.."
	} else {
		rangeOp = ".."
	}
	if !r.exclTo {
		rangeOp += "="
	}

	condition := strings.TrimPrefix(r.key.render(ctx), ".") +
		" " + string(OpIn) + " " +
		fromVar + rangeOp + toVar

	return guardSources(ctx, condition, r.key)
}
