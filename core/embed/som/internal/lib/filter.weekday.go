//go:build embed

package lib

import "time"

type Weekday[M any] = Ordered[M, time.Weekday]

type WeekdayPtr[M any] = OrderedPtr[M, time.Weekday]

func NewWeekday[M any](key Key[M]) *Weekday[M] {
	return NewOrdered[M, time.Weekday](key)
}

func NewWeekdayPtr[M any](key Key[M]) *WeekdayPtr[M] {
	return NewOrderedPtr[M, time.Weekday](key)
}
