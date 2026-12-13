package basic

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/surrealdb/surrealdb.go/v2"
	"github.com/surrealdb/surrealdb.go/v2/pkg/connection"
	"gotest.tools/v3/assert"
	"som.test/gen/som"
	"som.test/gen/som/filter"
	"som.test/gen/som/repo"
)

func TestClassOf(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want som.ErrorClass
	}{
		{"nil", nil, som.ClassNone},
		{"unknown", errors.New("something broke"), som.ClassInternal},
		{"not found", som.ErrNotFound, som.ClassNotFound},
		{"wrapped not found", fmt.Errorf("read user: %w", som.ErrNotFound), som.ClassNotFound},
		{"optimistic lock", fmt.Errorf("%w: %w", som.ErrOptimisticLock, errors.New("cause")), som.ClassConflict},
		{"already deleted", som.ErrAlreadyDeleted, som.ClassConflict},
		{"already exists", &som.ServerError{Kind: som.KindAlreadyExists}, som.ClassConflict},
		{"assert", &som.AssertError{Field: "name", Message: "too short"}, som.ClassInvalid},
		{"empty id", som.ErrEmptyID, som.ClassInvalid},
		{"nil id", som.ErrNilID, som.ClassInvalid},
		{"invalid utf8", fmt.Errorf("%w: all_types.field_string", som.ErrInvalidUTF8), som.ClassInvalid},
		{"index building", som.ErrIndexBuilding, som.ClassRetry},
		{"canceled", context.Canceled, som.ClassCanceled},
		{"deadline", fmt.Errorf("query: %w", context.DeadlineExceeded), som.ClassCanceled},
		{"client closed", surrealdb.ErrClientClosed, som.ClassUnavailable},
		{"connection", &som.ServerError{Kind: som.KindConnection}, som.ClassUnavailable},
		{"driver already exists", connection.NewStatementError("exists", som.KindAlreadyExists, nil), som.ClassConflict},
		{"driver transaction conflict", wrappedDriverError(som.KindQuery, "TransactionConflict"), som.ClassRetry},
		{"driver cancelled", wrappedDriverError(som.KindQuery, "Cancelled"), som.ClassCanceled},
		{"driver timed out", wrappedDriverError(som.KindQuery, "TimedOut"), som.ClassUnavailable},
		{"driver not found", connection.NewStatementError("no table", som.KindNotFound, nil), som.ClassInternal},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, som.ClassOf(testCase.err), testCase.want)
		})
	}
}

// wrappedDriverError builds an error as the driver returns it for a failed
// statement, wrapped as som returns it.
func wrappedDriverError(kind, detail string) error {
	driverErr := connection.NewStatementError("failed", kind, map[string]any{"kind": detail})

	return fmt.Errorf("query statement 0 failed: %w", driverErr)
}

func TestClassOfSeesThroughStatementError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()

	_, err := client.AllTypesRepo().Query().All(canceledCtx)
	assert.Equal(t, som.ClassOf(err), som.ClassCanceled, "got: %v", err)
}

func TestClassOfFailedStatement(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	setup := []string{
		"DEFINE TABLE class_of SCHEMAFULL",
		"DEFINE FIELD name ON class_of TYPE string",
		"DEFINE FIELD age ON class_of TYPE int ASSERT $value >= 0",
		"DEFINE INDEX class_of_name ON class_of FIELDS name UNIQUE",
		"CREATE class_of:one SET name = 'one', age = 1",
	}

	for _, statement := range setup {
		_, err := client.Raw(ctx, statement, nil)
		assert.NilError(t, err, statement)
	}

	cases := []struct {
		statement string
		want      som.ErrorClass
	}{
		{"CREATE class_of:two SET name = 'one', age = 2", som.ClassConflict},
		{"CREATE class_of:one SET name = 'three', age = 3", som.ClassConflict},
		{"CREATE class_of:four SET name = 4, age = 4", som.ClassInvalid},
		{"CREATE class_of:five SET name = 'five', age = -1", som.ClassInvalid},
		{"THROW 'rejected'", som.ClassInvalid},
		{"SELECT * FROM sleep(2s) TIMEOUT 100ms", som.ClassUnavailable},
		{"SELECT * FROM missing_table", som.ClassInternal},
		{"SELECT * FROM class_of WHERE", som.ClassInternal},
	}

	for _, testCase := range cases {
		_, err := client.Raw(ctx, testCase.statement, nil)
		assert.Equal(t, som.ClassOf(err), testCase.want, "%s: %v", testCase.statement, err)
	}
}

func TestStatementErrorCarriesStatement(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	const statement = "SELECT * FROM missing_table"

	_, err := client.Raw(ctx, statement, nil)
	assert.Assert(t, err != nil)

	var statementErr *som.StatementError
	assert.Assert(t, errors.As(err, &statementErr), "got: %v", err)
	assert.Equal(t, statementErr.Statement, statement)
	assert.Assert(t, !strings.Contains(err.Error(), statement),
		"statement must stay out of the message by default, got: %v", err)
}

func TestStatementErrorDetailed(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabaseWith(ctx, t, func(config *repo.Config) {
		config.DetailedErrors = true
	})
	defer cleanup()

	const statement = "SELECT * FROM missing_table"

	_, err := client.Raw(ctx, statement, nil)
	assert.Assert(t, err != nil)
	assert.Assert(t, strings.Contains(err.Error(), "[statement: "+statement+"]"), "got: %v", err)
}

// A detailed error shows the statement with its placeholders, so the values
// bound to them never end up in the message.
func TestStatementErrorDetailedHidesValues(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabaseWith(ctx, t, func(config *repo.Config) {
		config.DetailedErrors = true
	})
	defer cleanup()

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()

	_, err := client.AllTypesRepo().Query().
		Where(filter.AllTypes.FieldString.Equal("secret")).
		All(canceledCtx)
	assert.Assert(t, err != nil)

	assert.Assert(t, strings.Contains(err.Error(), "[statement: SELECT"), "got: %v", err)
	assert.Assert(t, !strings.Contains(err.Error(), "secret"), "got: %v", err)
}
