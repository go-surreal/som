package basic

// Throwaway: verifies how SurrealDB compares NONE and NULL, and what som's
// filters match on optional fields. Delete after reading the output.

import (
	"context"
	"testing"
	"time"

	"gotest.tools/v3/assert"
	"som.test/gen/som/filter"
	"som.test/gen/som/query"
	"som.test/model"
)

func TestZZNoneSemanticsRaw(t *testing.T) {
	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	setup := []string{
		"DEFINE TABLE zz SCHEMALESS",
		"CREATE zz:x SET name = 'x', v = 'x'",
		"CREATE zz:y SET name = 'y', v = 'y'",
		"CREATE zz:null SET name = 'null', v = NULL",
		"CREATE zz:none SET name = 'none'",
	}

	for _, statement := range setup {
		_, err := client.Raw(ctx, statement, nil)
		assert.NilError(t, err, statement)
	}

	conditions := []string{
		"v = 'x'",
		"v != 'x'",
		"!(v = 'x')",
		"v NOT IN ['x']",
		"v NOTINSIDE ['x']",
		"v IN ['x', NULL]",
		"v IN ['x', NONE]",
		"v = NONE",
		"v = NULL",
		"v == NONE",
		"v == NULL",
		"v != NONE",
		"v != NULL",
		"v < 'z'",
		"v <= 'z'",
		"v > 'a'",
		"v >= 'a'",
		"!(v > 'a')",
		"v < 'a'",
	}

	for _, condition := range conditions {
		statement := "SELECT VALUE name FROM zz WHERE " + condition + " ORDER BY name"

		result, err := client.Raw(ctx, statement, nil)
		if err != nil {
			t.Logf("%-22s ERROR %v", condition, err)
			continue
		}

		names, err := result.Scan[string]()
		if err != nil {
			t.Logf("%-22s SCAN ERROR %v", condition, err)
			continue
		}

		t.Logf("%-22s -> %v", condition, names)
	}

	result, err := client.Raw(ctx, "SELECT VALUE name FROM zz ORDER BY v ASC", nil)
	assert.NilError(t, err)

	names, err := result.Scan[string]()
	assert.NilError(t, err)
	t.Logf("%-22s -> %v", "ORDER BY v ASC", names)
}

func TestZZNoneSemanticsFilters(t *testing.T) {
	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	five := 5
	ten := 10

	for _, value := range []*int{&five, &ten, nil} {
		err := client.AllTypesRepo().Create(ctx, &model.AllTypes{
			FieldString: "zz",
			FieldIntPtr: value,
			FieldMonth:  time.January,
		})
		assert.NilError(t, err)
	}

	base := client.AllTypesRepo().Query().
		Where(filter.AllTypes.FieldString.Equal("zz"))

	field := filter.AllTypes.FieldIntPtr

	cases := []struct {
		name  string
		query query.Builder[model.AllTypes]
	}{
		{"Equal(5)", base.Where(field.Equal(5))},
		{"NotEqual(5)", base.Where(field.NotEqual(5))},
		{"Not(Equal(5))", base.Where(filter.Not(field.Equal(5)))},
		{"NotIn([5])", base.Where(field.NotIn([]int{5}))},
		{"LessThan(10)", base.Where(field.LessThan(10))},
		{"LessThanEqual(10)", base.Where(field.LessThanEqual(10))},
		{"GreaterThan(5)", base.Where(field.GreaterThan(5))},
		{"Not(GreaterThan(5))", base.Where(filter.Not(field.GreaterThan(5)))},
		{"Nil(true)", base.Where(field.Nil(true))},
	}

	for _, testCase := range cases {
		records, err := testCase.query.All(ctx)
		if err != nil {
			t.Logf("%-20s ERROR %v", testCase.name, err)
			continue
		}

		values := make([]any, 0, len(records))
		for _, record := range records {
			if record.FieldIntPtr == nil {
				values = append(values, "nil")
				continue
			}
			values = append(values, *record.FieldIntPtr)
		}

		t.Logf("%-20s -> %v    %s", testCase.name, values, testCase.query.Describe())
	}
}
