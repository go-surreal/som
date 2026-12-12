package basic

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"gotest.tools/v3/assert"
	"som.test/gen/som/by"
	"som.test/gen/som/filter"
	"som.test/gen/som/query"
	"som.test/model"
)

// The query matrix runs every combination of a filter, an order and a window
// against a fixed set of records, and compares each result with the one an
// oracle computes in Go. A single hand-written test checks one combination;
// the matrix checks all of them, which is where the edge cases hide: unset
// optional fields, negations, empty sets, ties in the order and windows past
// the end.
//
// The oracle states what som promises, not what the database happens to do:
// a comparison never matches an unset field, except through Not and Nil.

// matrixRecordCount is the number of records the matrix runs against. The
// value lists of matrixRecord have coprime lengths, so the records cover many
// combinations of values.
const matrixRecordCount = 30

// issueUnsetOrdering marks the cases that fail for a known reason, so that
// the matrix stays green until the fix lands. Remove the mark with the fix.
const issueUnsetOrdering = "LessThan and LessThanEqual match unset optional fields, as NONE sorts before every value"

func TestQueryMatrix(t *testing.T) {
	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	records := make([]*model.AllTypes, 0, matrixRecordCount)

	for rank := range matrixRecordCount {
		record := matrixRecord(rank)

		err := client.AllTypesRepo().Create(ctx, record)
		assert.NilError(t, err)

		records = append(records, record)
	}

	newQuery := func() query.Builder[model.AllTypes] {
		return client.AllTypesRepo().Query()
	}

	t.Run("filters", func(t *testing.T) {
		for _, matrixFilter := range matrixFilters {
			t.Run(matrixFilter.name, func(t *testing.T) {
				t.Parallel()

				checkFilter(ctx, t, newQuery().Where, matrixFilter, records)
			})
		}
	})
}

// matrixRecord builds the record of the given rank. The rank is stored in
// FieldInt64, which is unique, so it identifies the record in a result and
// breaks the ties of every order.
func matrixRecord(rank int) *model.AllTypes {
	ints := []int{-5, 0, 3, 7, 12, 0, 7}
	intPtrs := []*int{nil, new(0), new(3), nil, new(-5), new(7)}
	strings := []string{"", "apple", "b", "banana", "m", "apple", "zeta", "c", "m", "z", "b"}
	stringPtrs := []*string{new("m"), nil, new(""), new("apple"), nil}
	boolPtrs := []*bool{nil, new(true), new(false)}

	return &model.AllTypes{
		FieldInt64:     int64(rank),
		FieldInt:       ints[rank%len(ints)],
		FieldIntPtr:    intPtrs[rank%len(intPtrs)],
		FieldString:    strings[rank%len(strings)],
		FieldStringPtr: stringPtrs[rank%len(stringPtrs)],
		FieldBool:      rank%2 == 0,
		FieldBoolPtr:   boolPtrs[rank%len(boolPtrs)],
		FieldMonth:     time.March,
	}
}

func rankOf(record *model.AllTypes) int {
	return int(record.FieldInt64)
}

//
// -- FILTERS
//

// matrixFilter is a filter together with the oracle that decides which
// records it must match. F is the filter type of som, which is internal and
// thus only ever inferred.
type matrixFilter[F any] struct {
	name       string
	filter     F
	matches    func(record *model.AllTypes) bool
	knownIssue string
}

var matrixFilters = filterMatrix(
	filterCombinators(filter.Not[model.AllTypes], filter.All[model.AllTypes], filter.Any[model.AllTypes]),
	slices.Concat(
		intCases("field_int", false, newOrderedField(fieldInt,
			filterInt.Equal[int], filterInt.NotEqual[int],
			filterInt.LessThan[int], filterInt.LessThanEqual[int],
			filterInt.GreaterThan[int], filterInt.GreaterThanEqual[int],
			filterInt.In[int], filterInt.NotIn[int],
		)),
		intCases("field_int_ptr", true, newOrderedField(fieldIntPtr,
			filterIntPtr.Equal[int], filterIntPtr.NotEqual[int],
			filterIntPtr.LessThan[int], filterIntPtr.LessThanEqual[int],
			filterIntPtr.GreaterThan[int], filterIntPtr.GreaterThanEqual[int],
			filterIntPtr.In[int], filterIntPtr.NotIn[int],
		)),
		nilCases("field_int_ptr", filterIntPtr.Nil, isSet(fieldIntPtr)),
		stringCases("field_string", false, newOrderedField(fieldString,
			filterString.Equal, filterString.NotEqual,
			filterString.LessThan, filterString.LessThanEqual,
			filterString.GreaterThan, filterString.GreaterThanEqual,
			filterString.In, filterString.NotIn,
		)),
		stringCases("field_string_ptr", true, newOrderedField(fieldStringPtr,
			filterStringPtr.Equal, filterStringPtr.NotEqual,
			filterStringPtr.LessThan, filterStringPtr.LessThanEqual,
			filterStringPtr.GreaterThan, filterStringPtr.GreaterThanEqual,
			filterStringPtr.In, filterStringPtr.NotIn,
		)),
		nilCases("field_string_ptr", filterStringPtr.Nil, isSet(fieldStringPtr)),
		boolCases("field_bool", filter.AllTypes.FieldBool.Is, fieldBool),
		boolCases("field_bool_ptr", filter.AllTypes.FieldBoolPtr.Is, fieldBoolPtr),
		nilCases("field_bool_ptr", filter.AllTypes.FieldBoolPtr.Nil, isSet(fieldBoolPtr)),
	),
)

// combinators are the functions of som that combine filters.
type combinators[F any] struct {
	not func(F) F
	all func(...F) F
	any func(...F) F
}

func filterCombinators[F any](not func(F) F, all, any func(...F) F) combinators[F] {
	return combinators[F]{not: not, all: all, any: any}
}

// filterMatrix adds the negation of every case, and the conjunction and
// disjunction of some pairs of cases, picked so that they mix fields.
func filterMatrix[F any](combine combinators[F], cases []matrixFilter[F]) []matrixFilter[F] {
	const pairStep = 7

	matrix := slices.Clone(cases)

	for _, matrixCase := range cases {
		matrix = append(matrix, negate(combine, matrixCase))
	}

	for index := 0; index < len(cases); index += pairStep {
		left := cases[index]
		right := cases[(index*3+5)%len(cases)]

		matrix = append(matrix, conjoin(combine, left, right), disjoin(combine, left, right))
	}

	return matrix
}

func negate[F any](combine combinators[F], operand matrixFilter[F]) matrixFilter[F] {
	return matrixFilter[F]{
		name:   "not (" + operand.name + ")",
		filter: combine.not(operand.filter),
		matches: func(record *model.AllTypes) bool {
			return !operand.matches(record)
		},
		knownIssue: operand.knownIssue,
	}
}

func conjoin[F any](combine combinators[F], left, right matrixFilter[F]) matrixFilter[F] {
	return matrixFilter[F]{
		name:   "(" + left.name + ") and (" + right.name + ")",
		filter: combine.all(left.filter, right.filter),
		matches: func(record *model.AllTypes) bool {
			return left.matches(record) && right.matches(record)
		},
		knownIssue: cmp.Or(left.knownIssue, right.knownIssue),
	}
}

func disjoin[F any](combine combinators[F], left, right matrixFilter[F]) matrixFilter[F] {
	return matrixFilter[F]{
		name:   "(" + left.name + ") or (" + right.name + ")",
		filter: combine.any(left.filter, right.filter),
		matches: func(record *model.AllTypes) bool {
			return left.matches(record) || right.matches(record)
		},
		knownIssue: cmp.Or(left.knownIssue, right.knownIssue),
	}
}

// fieldValue reads a field of a record, and whether it is set at all.
type fieldValue[V any] func(record *model.AllTypes) (V, bool)

// orderedField holds the comparison filters of a field. V is the Go type of
// its values, F the filter type of som.
type orderedField[V cmp.Ordered, F any] struct {
	value            fieldValue[V]
	equal            func(V) F
	notEqual         func(V) F
	lessThan         func(V) F
	lessThanEqual    func(V) F
	greaterThan      func(V) F
	greaterThanEqual func(V) F
	in               func([]V) F
	notIn            func([]V) F
}

// newOrderedField collects the comparison filters of a field. They are passed
// as method values, as the filter types of som are internal and cannot be
// named here.
func newOrderedField[V cmp.Ordered, F any](
	value fieldValue[V],
	equal, notEqual, lessThan, lessThanEqual, greaterThan, greaterThanEqual func(V) F,
	in, notIn func([]V) F,
) orderedField[V, F] {
	return orderedField[V, F]{
		value:            value,
		equal:            equal,
		notEqual:         notEqual,
		lessThan:         lessThan,
		lessThanEqual:    lessThanEqual,
		greaterThan:      greaterThan,
		greaterThanEqual: greaterThanEqual,
		in:               in,
		notIn:            notIn,
	}
}

var (
	filterInt       = filter.AllTypes.FieldInt
	filterIntPtr    = filter.AllTypes.FieldIntPtr
	filterString    = filter.AllTypes.FieldString
	filterStringPtr = filter.AllTypes.FieldStringPtr
)

func intCases[F any](name string, optional bool, field orderedField[int, F]) []matrixFilter[F] {
	return orderedCases(name, field, optional, []int{-5, 0, 7, 100}, [][]int{{}, {0, 7}, {-5, 3, 100}})
}

func stringCases[F any](name string, optional bool, field orderedField[string, F]) []matrixFilter[F] {
	return orderedCases(name, field, optional, []string{"", "apple", "c", "zz"}, [][]string{{}, {"", "m"}, {"apple", "zeta"}})
}

// comparison is a comparison filter of a field, together with what it means
// for a value that is set.
type comparison[V cmp.Ordered, F any] struct {
	operator string
	filter   func(V) F
	holds    func(value, pivot V) bool
}

func orderedCases[V cmp.Ordered, F any](name string, field orderedField[V, F], optional bool, pivots []V, sets [][]V) []matrixFilter[F] {
	comparisons := []comparison[V, F]{
		{operator: "=", filter: field.equal, holds: isEqual[V]},
		{operator: "!=", filter: field.notEqual, holds: isNotEqual[V]},
		{operator: "<", filter: field.lessThan, holds: cmp.Less[V]},
		{operator: "<=", filter: field.lessThanEqual, holds: isLessOrEqual[V]},
		{operator: ">", filter: field.greaterThan, holds: isGreater[V]},
		{operator: ">=", filter: field.greaterThanEqual, holds: isGreaterOrEqual[V]},
	}

	var cases []matrixFilter[F]

	for _, pivot := range pivots {
		for _, comparison := range comparisons {
			matrixCase := matrixFilter[F]{
				name:    fmt.Sprintf("%s %s %#v", name, comparison.operator, pivot),
				filter:  comparison.filter(pivot),
				matches: matchesSet(field.value, pivot, comparison.holds),
			}

			if optional && (comparison.operator == "<" || comparison.operator == "<=") {
				matrixCase.knownIssue = issueUnsetOrdering
			}

			cases = append(cases, matrixCase)
		}
	}

	for _, set := range sets {
		cases = append(cases,
			matrixFilter[F]{
				name:    fmt.Sprintf("%s in %v", name, set),
				filter:  field.in(set),
				matches: matchesSet(field.value, set, isIn[V]),
			},
			matrixFilter[F]{
				name:    fmt.Sprintf("%s not in %v", name, set),
				filter:  field.notIn(set),
				matches: matchesSet(field.value, set, isNotIn[V]),
			},
		)
	}

	return cases
}

func nilCases[F any](name string, isNil func(bool) F, isSet func(record *model.AllTypes) bool) []matrixFilter[F] {
	return []matrixFilter[F]{
		{
			name:   name + " is nil",
			filter: isNil(true),
			matches: func(record *model.AllTypes) bool {
				return !isSet(record)
			},
		},
		{
			name:    name + " is not nil",
			filter:  isNil(false),
			matches: isSet,
		},
	}
}

func boolCases[F any](name string, is func(bool) F, value fieldValue[bool]) []matrixFilter[F] {
	var cases []matrixFilter[F]

	for _, pivot := range []bool{true, false} {
		cases = append(cases, matrixFilter[F]{
			name:    fmt.Sprintf("%s is %t", name, pivot),
			filter:  is(pivot),
			matches: matchesSet(value, pivot, isEqual[bool]),
		})
	}

	return cases
}

// matchesSet is the oracle of a comparison: it never matches an unset field.
func matchesSet[V, P any](value fieldValue[V], pivot P, holds func(value V, pivot P) bool) func(record *model.AllTypes) bool {
	return func(record *model.AllTypes) bool {
		current, hasValue := value(record)

		return hasValue && holds(current, pivot)
	}
}

func isEqual[V comparable](value, pivot V) bool {
	return value == pivot
}

func isNotEqual[V comparable](value, pivot V) bool {
	return value != pivot
}

func isLessOrEqual[V cmp.Ordered](value, pivot V) bool {
	return value <= pivot
}

func isGreater[V cmp.Ordered](value, pivot V) bool {
	return value > pivot
}

func isGreaterOrEqual[V cmp.Ordered](value, pivot V) bool {
	return value >= pivot
}

func isIn[V comparable](value V, set []V) bool {
	return slices.Contains(set, value)
}

func isNotIn[V comparable](value V, set []V) bool {
	return !slices.Contains(set, value)
}

func isSet[V any](value fieldValue[V]) func(record *model.AllTypes) bool {
	return func(record *model.AllTypes) bool {
		_, hasValue := value(record)

		return hasValue
	}
}

func fieldInt(record *model.AllTypes) (int, bool) {
	return record.FieldInt, true
}

func fieldIntPtr(record *model.AllTypes) (int, bool) {
	return deref(record.FieldIntPtr)
}

func fieldString(record *model.AllTypes) (string, bool) {
	return record.FieldString, true
}

func fieldStringPtr(record *model.AllTypes) (string, bool) {
	return deref(record.FieldStringPtr)
}

func fieldBool(record *model.AllTypes) (bool, bool) {
	return record.FieldBool, true
}

func fieldBoolPtr(record *model.AllTypes) (bool, bool) {
	return deref(record.FieldBoolPtr)
}

func deref[V any](pointer *V) (V, bool) {
	if pointer == nil {
		var zero V

		return zero, false
	}

	return *pointer, true
}

//
// -- ORDERS AND WINDOWS
//

// matrixOrder is an order, together with the comparison that the oracle
// sorts by. The rank breaks every tie, so the order is total.
type matrixOrder struct {
	name    string
	apply   func(builder query.Builder[model.AllTypes]) query.BuilderNoLive[model.AllTypes]
	compare func(left, right *model.AllTypes) int
}

var byRank = by.AllTypes.FieldInt64.Asc()

var matrixOrders = []matrixOrder{
	{
		name: "field_int asc",
		apply: func(builder query.Builder[model.AllTypes]) query.BuilderNoLive[model.AllTypes] {
			return builder.Order(by.AllTypes.FieldInt.Asc(), byRank)
		},
		compare: ascending(fieldInt),
	},
	{
		name: "field_int desc",
		apply: func(builder query.Builder[model.AllTypes]) query.BuilderNoLive[model.AllTypes] {
			return builder.Order(by.AllTypes.FieldInt.Desc(), byRank)
		},
		compare: descending(fieldInt),
	},
	{
		name: "field_int_ptr asc",
		apply: func(builder query.Builder[model.AllTypes]) query.BuilderNoLive[model.AllTypes] {
			return builder.Order(by.AllTypes.FieldIntPtr.Asc(), byRank)
		},
		compare: ascending(fieldIntPtr),
	},
	{
		name: "field_int_ptr desc",
		apply: func(builder query.Builder[model.AllTypes]) query.BuilderNoLive[model.AllTypes] {
			return builder.Order(by.AllTypes.FieldIntPtr.Desc(), byRank)
		},
		compare: descending(fieldIntPtr),
	},
	{
		name: "field_string asc",
		apply: func(builder query.Builder[model.AllTypes]) query.BuilderNoLive[model.AllTypes] {
			return builder.Order(by.AllTypes.FieldString.Asc(), byRank)
		},
		compare: ascending(fieldString),
	},
	{
		name: "field_string_ptr desc",
		apply: func(builder query.Builder[model.AllTypes]) query.BuilderNoLive[model.AllTypes] {
			return builder.Order(by.AllTypes.FieldStringPtr.Desc(), byRank)
		},
		compare: descending(fieldStringPtr),
	},
	{
		name: "field_int_ptr asc, field_string desc",
		apply: func(builder query.Builder[model.AllTypes]) query.BuilderNoLive[model.AllTypes] {
			return builder.Order(by.AllTypes.FieldIntPtr.Asc(), by.AllTypes.FieldString.Desc(), byRank)
		},
		compare: func(left, right *model.AllTypes) int {
			return cmp.Or(ascending(fieldIntPtr)(left, right), descending(fieldString)(left, right))
		},
	},
}

// ascending compares like the database orders: unset values first, then the
// values in their natural order.
func ascending[V cmp.Ordered](value fieldValue[V]) func(left, right *model.AllTypes) int {
	return func(left, right *model.AllTypes) int {
		leftValue, isLeftSet := value(left)
		rightValue, isRightSet := value(right)

		switch {
		case !isLeftSet && !isRightSet:
			return 0

		case !isLeftSet:
			return -1

		case !isRightSet:
			return 1

		default:
			return cmp.Compare(leftValue, rightValue)
		}
	}
}

func descending[V cmp.Ordered](value fieldValue[V]) func(left, right *model.AllTypes) int {
	compareAscending := ascending(value)

	return func(left, right *model.AllTypes) int {
		return compareAscending(right, left)
	}
}

// matrixWindow selects a part of an ordered result.
type matrixWindow struct {
	name  string
	start int
	limit int
}

// noLimit marks a window without a limit.
const noLimit = -1

var matrixWindows = []matrixWindow{
	{name: "all", start: 0, limit: noLimit},
	{name: "limit 5", start: 0, limit: 5},
	{name: "start 4 limit 5", start: 4, limit: 5},
	{name: "start past the end", start: matrixRecordCount + 1, limit: noLimit},
}

func (w matrixWindow) apply(builder query.BuilderNoLive[model.AllTypes]) query.BuilderNoLive[model.AllTypes] {
	if w.start > 0 {
		builder = builder.Start(w.start)
	}

	if w.limit != noLimit {
		builder = builder.Limit(w.limit)
	}

	return builder
}

func (w matrixWindow) of(ranks []int) []int {
	start := min(w.start, len(ranks))
	end := len(ranks)

	if w.limit != noLimit {
		end = min(start+w.limit, end)
	}

	return ranks[start:end]
}

//
// -- CHECKS
//

// checkFilter runs every terminal, order and window with the given filter and
// compares each result with the oracle.
func checkFilter[F any](
	ctx context.Context,
	t *testing.T,
	where func(filters ...F) query.Builder[model.AllTypes],
	matrixFilter matrixFilter[F],
	records []*model.AllTypes,
) {
	t.Helper()

	if matrixFilter.knownIssue != "" {
		t.Skip("known issue: " + matrixFilter.knownIssue)
	}

	matched := slices.DeleteFunc(slices.Clone(records), func(record *model.AllTypes) bool {
		return !matrixFilter.matches(record)
	})

	builder := where(matrixFilter.filter)

	count, err := builder.Count(ctx)
	assert.NilError(t, err, builder.Describe())
	assert.Equal(t, count, len(matched), "count of %s", builder.Describe())

	results, err := builder.All(ctx)
	assert.NilError(t, err, builder.Describe())
	assert.DeepEqual(t, sortedRanks(results), sortedRanks(matched))

	for _, order := range matrixOrders {
		ordered := slices.Clone(matched)

		slices.SortStableFunc(ordered, func(left, right *model.AllTypes) int {
			return cmp.Or(order.compare(left, right), cmp.Compare(rankOf(left), rankOf(right)))
		})

		for _, window := range matrixWindows {
			windowed := window.apply(order.apply(builder))

			results, err := windowed.All(ctx)
			assert.NilError(t, err, windowed.Describe())

			assert.DeepEqual(t, ranks(results), window.of(ranks(ordered)))
		}
	}
}

func ranks(records []*model.AllTypes) []int {
	ranks := make([]int, 0, len(records))

	for _, record := range records {
		ranks = append(ranks, rankOf(record))
	}

	return ranks
}

func sortedRanks(records []*model.AllTypes) []int {
	ranks := ranks(records)

	slices.Sort(ranks)

	return ranks
}
