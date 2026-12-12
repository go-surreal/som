// Package allocbudget guards the allocations of the generated code. Each
// operation has a budget, the number of allocations it takes today. An
// operation that takes more fails the test, so a regression shows up in the
// change that causes it, instead of in a profile much later.
//
// The queries run against a fake database that answers with a fixed response,
// so only the work of som is measured: building the statement and decoding
// the result. The driver and the database are left out.
//
// An operation that takes fewer allocations fails as well, until its budget
// is lowered to the new number. Otherwise the gain could get lost again
// without notice.
package allocbudget

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"som.test/gen/som"
	"som.test/gen/som/by"
	"som.test/gen/som/conv"
	"som.test/gen/som/filter"
	"som.test/gen/som/query"
	"som.test/model"
)

// measuredRuns is the number of runs that the allocations are averaged over.
const measuredRuns = 100

// recordCount is the number of records in the responses of the queries that
// read many records.
const recordCount = 100

type budget struct {
	name   string
	allocs float64
	run    func(t *testing.T) func()
}

var budgets = []budget{
	{
		name:   "describe a filtered, ordered and limited query",
		allocs: 27,
		run:    describeQuery,
	},
	{
		name:   "count records",
		allocs: 14,
		run:    countRecords,
	},
	{
		name:   "read no record",
		allocs: 11,
		run:    readAllTypes(0),
	},
	{
		name:   "read one record with all field types",
		allocs: 129,
		run:    readAllTypes(1),
	},
	{
		name:   fmt.Sprintf("read %d records with all field types", recordCount),
		allocs: 11613,
		run:    readAllTypes(recordCount),
	},
	{
		name:   fmt.Sprintf("read %d records with a single field", recordCount),
		allocs: 2813,
		run:    readSlugs(recordCount),
	},
}

func TestAllocationBudgets(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector allocates on its own, which distorts the numbers")
	}

	for _, budget := range budgets {
		t.Run(budget.name, func(t *testing.T) {
			operation := budget.run(t)

			allocs := testing.AllocsPerRun(measuredRuns, operation)

			switch {
			case allocs > budget.allocs:
				t.Errorf("takes %v allocations, over its budget of %v", allocs, budget.allocs)

			case allocs < budget.allocs:
				t.Errorf("takes %v allocations, under its budget of %v: lower the budget to lock in the gain", allocs, budget.allocs)
			}
		})
	}
}

func describeQuery(t *testing.T) func() {
	database := &fakeDatabase{}

	return func() {
		statement := query.NewAllTypes(database).
			Where(
				filter.AllTypes.FieldString.Equal("value"),
				filter.AllTypes.FieldInt.GreaterThan(3),
			).
			Order(by.AllTypes.FieldInt.Asc()).
			Limit(10).
			Describe()

		if statement == "" {
			t.Fatal("the query has no statement")
		}
	}
}

func countRecords(t *testing.T) func() {
	const count = 3

	database := &fakeDatabase{
		response: respondWith(t, map[string]int{"count": count}),
	}

	ctx := context.Background()

	return func() {
		counted, err := query.NewAllTypes(database).Count(ctx)
		if err != nil {
			t.Fatalf("could not count records: %v", err)
		}

		if counted != count {
			t.Fatalf("counted %d records, want %d", counted, count)
		}
	}
}

func readAllTypes(count int) func(t *testing.T) func() {
	return func(t *testing.T) func() {
		records := make([]*conv.AllTypes, 0, count)

		for range count {
			records = append(records, newAllTypes())
		}

		database := &fakeDatabase{
			response: respondWith(t, records...),
		}

		return readAll(t, query.NewAllTypes(database), count)
	}
}

func readSlugs(count int) func(t *testing.T) func() {
	return func(t *testing.T) func() {
		records := make([]*conv.Slug, 0, count)

		for index := range count {
			records = append(records, &conv.Slug{
				Slug: model.Slug{
					Node:  som.NewNode[som.String](som.String(fmt.Sprintf("slug-%d", index))),
					Title: "title",
				},
			})
		}

		database := &fakeDatabase{
			response: respondWith(t, records...),
		}

		return readAll(t, query.NewSlug(database), count)
	}
}

type allReader[R any] interface {
	All(ctx context.Context) ([]R, error)
}

func readAll[R any](t *testing.T, builder allReader[R], count int) func() {
	ctx := context.Background()

	return func() {
		records, err := builder.All(ctx)
		if err != nil {
			t.Fatalf("could not read records: %v", err)
		}

		if len(records) != count {
			t.Fatalf("read %d records, want %d", len(records), count)
		}
	}
}

func newAllTypes() *conv.AllTypes {
	return &conv.AllTypes{
		AllTypes: model.AllTypes{
			Node:          som.NewNode[som.ULID](som.ULID(uuid.NewString())),
			FieldString:   "value",
			FieldInt:      42,
			FieldFloat64:  3.14,
			FieldBool:     true,
			FieldTime:     time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC),
			FieldDuration: 5 * time.Hour,
			FieldUUID:     uuid.New(),
			FieldMonth:    time.March,
		},
	}
}
