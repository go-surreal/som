package basic

import (
	"context"
	"errors"
	"testing"
	"time"

	"gotest.tools/v3/assert"
	"som.test/gen/som"
	"som.test/model"
)

const invalidUTF8 = "\x80"

func TestInvalidUTF8(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	valid := "valid"
	invalid := invalidUTF8

	t.Run("top-level field on create", func(t *testing.T) {
		err := client.AllTypesRepo().Create(ctx, &model.AllTypes{
			FieldMonth:  time.January,
			FieldString: invalidUTF8,
		})

		assertInvalidUTF8(t, err, "all_types.field_string")
	})

	t.Run("nested object in slice", func(t *testing.T) {
		err := client.AllTypesRepo().Create(ctx, &model.AllTypes{
			FieldMonth: time.January,
			FieldNestedDataSlice: []model.NestedData{
				{StringPtr: &valid},
				{StringPtr: &invalid},
			},
		})

		assertInvalidUTF8(t, err, "all_types.field_nested_data_slice[1].string_ptr")
	})

	t.Run("update", func(t *testing.T) {
		record := &model.AllTypes{FieldMonth: time.January, FieldString: valid}

		if err := client.AllTypesRepo().Create(ctx, record); err != nil {
			t.Fatal(err)
		}

		record.FieldString = invalidUTF8

		assertInvalidUTF8(t, client.AllTypesRepo().Update(ctx, record), "all_types.field_string")
	})

	t.Run("insert", func(t *testing.T) {
		err := client.AllTypesRepo().Insert(ctx, []*model.AllTypes{
			{FieldMonth: time.January, FieldString: valid},
			{FieldMonth: time.January, FieldString: invalidUTF8},
		})

		assertInvalidUTF8(t, err, "all_types.field_string")
	})

	t.Run("sink", func(t *testing.T) {
		err := client.EventLogRepo().Create(ctx, &model.EventLog{Category: invalidUTF8})

		assertInvalidUTF8(t, err, "event_log.category")
	})

	t.Run("create with string id", func(t *testing.T) {
		err := client.AllTypesRepo().CreateWithID(ctx, invalidUTF8, &model.AllTypes{FieldMonth: time.January})

		assertInvalidUTF8(t, err, "all_types.id")
	})

	t.Run("read string id", func(t *testing.T) {
		_, _, err := client.AllTypesRepo().Read(ctx, "a"+invalidUTF8+"b")

		assertInvalidUTF8(t, err, "all_types.id")
	})

	t.Run("read string id with cache", func(t *testing.T) {
		cachedCtx, cacheCleanup := som.WithCache[model.AllTypes](ctx, som.Eager())
		defer cacheCleanup()

		_, _, err := client.AllTypesRepo().Read(cachedCtx, invalidUTF8)

		assertInvalidUTF8(t, err, "all_types.id")
	})

	t.Run("read string id for update", func(t *testing.T) {
		txCtx, cancel := som.TxStart(ctx)
		defer cancel()

		_, _, err := client.AllTypesRepo().ReadForUpdate(txCtx, invalidUTF8)

		assertInvalidUTF8(t, err, "all_types.id")
	})

	t.Run("create with array key", func(t *testing.T) {
		weather := &model.Weather{
			Node: som.NewNode(model.WeatherKey{City: invalidUTF8, Date: time.Now()}),
		}

		assertInvalidUTF8(t, client.WeatherRepo().CreateWithID(ctx, weather), "weather.id[0]")
	})

	t.Run("read object key", func(t *testing.T) {
		_, _, err := client.PersonObjRepo().Read(ctx, model.PersonKey{Name: invalidUTF8, Age: 1})

		assertInvalidUTF8(t, err, "person_obj.id.name")
	})
}

// assertInvalidUTF8 checks that the error is ErrInvalidUTF8 and names the
// database path of the offending field.
func assertInvalidUTF8(t *testing.T, err error, path string) {
	t.Helper()

	assert.Assert(t, errors.Is(err, som.ErrInvalidUTF8), "expected ErrInvalidUTF8, got: %v", err)
	assert.ErrorContains(t, err, path)
}
