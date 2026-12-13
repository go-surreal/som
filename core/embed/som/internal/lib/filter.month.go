//go:build embed

package lib

import "time"

type Month[M any] = Ordered[M, time.Month]

type MonthPtr[M any] = OrderedPtr[M, time.Month]

func NewMonth[M any](key Key[M]) *Month[M] {
	return NewOrdered[M, time.Month](key)
}

func NewMonthPtr[M any](key Key[M]) *MonthPtr[M] {
	return NewOrderedPtr[M, time.Month](key)
}
