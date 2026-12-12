package basic

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"gotest.tools/v3/assert"
	"som.test/gen/som/filter"
	"som.test/gen/som/repo"
	"som.test/model"
)

func TestLoggingReportsOnlyFailuresAtInfo(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	recorder := &logRecorder{}

	client, cleanup := prepareDatabaseWith(ctx, t, func(config *repo.Config) {
		config.Logger = slog.New(recorder.handler(slog.LevelInfo))
	})
	defer cleanup()

	recorder.reset()

	_, err := client.AllTypesRepo().Query().All(ctx)
	assert.NilError(t, err)
	assert.Equal(t, len(recorder.all()), 0, "a fast, successful call must not be logged at info")

	const statement = "SELECT * FROM missing_table"

	_, err = client.Raw(ctx, statement, nil)
	assert.Assert(t, err != nil)

	records := recorder.all()
	assert.Equal(t, len(records), 1)
	assert.Equal(t, records[0].level, slog.LevelError)
	assert.Equal(t, records[0].attrs["statement"], statement)
	assert.Assert(t, strings.Contains(records[0].attrs["error"], "missing_table"), "got: %v", records[0].attrs)
}

func TestLoggingReportsRejectionsAsWarning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	recorder := &logRecorder{}

	client, cleanup := prepareDatabaseWith(ctx, t, func(config *repo.Config) {
		config.Logger = slog.New(recorder.handler(slog.LevelInfo))
	})
	defer cleanup()

	recorder.reset()

	_, err := client.Raw(ctx, "THROW 'rejected'", nil)
	assert.Assert(t, err != nil)

	records := recorder.all()
	assert.Equal(t, len(records), 1)
	assert.Equal(t, records[0].level, slog.LevelWarn)
	assert.Equal(t, records[0].message, "database call rejected")
}

func TestLoggingReportsSlowCalls(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	recorder := &logRecorder{}

	client, cleanup := prepareDatabaseWith(ctx, t, func(config *repo.Config) {
		config.Logger = slog.New(recorder.handler(slog.LevelInfo))
		config.SlowThreshold = time.Nanosecond
	})
	defer cleanup()

	recorder.reset()

	_, err := client.AllTypesRepo().Query().All(ctx)
	assert.NilError(t, err)

	records := recorder.all()
	assert.Equal(t, len(records), 1)
	assert.Equal(t, records[0].level, slog.LevelWarn)
	assert.Assert(t, records[0].attrs["duration"] != "")
}

func TestLoggingReportsEveryCallAtDebug(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	recorder := &logRecorder{}

	client, cleanup := prepareDatabaseWith(ctx, t, func(config *repo.Config) {
		config.Logger = slog.New(recorder.handler(slog.LevelDebug))
	})
	defer cleanup()

	record := &model.AllTypes{FieldString: "logged", FieldMonth: time.January}
	assert.NilError(t, client.AllTypesRepo().Create(ctx, record))

	recorder.reset()

	_, _, err := client.AllTypesRepo().Read(ctx, string(record.ID()))
	assert.NilError(t, err)

	records := recorder.all()
	assert.Equal(t, len(records), 1)
	assert.Equal(t, records[0].level, slog.LevelDebug)
	assert.Equal(t, records[0].attrs["operation"], "select")
	assert.Equal(t, records[0].attrs["table"], "all_types")
}

func TestLoggingLeavesOutValues(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	recorder := &logRecorder{}

	client, cleanup := prepareDatabaseWith(ctx, t, func(config *repo.Config) {
		config.Logger = slog.New(recorder.handler(slog.LevelDebug))
	})
	defer cleanup()

	recorder.reset()

	_, err := client.AllTypesRepo().Query().
		Where(filter.AllTypes.FieldString.Equal("secret")).
		All(ctx)
	assert.NilError(t, err)

	records := recorder.all()
	assert.Equal(t, len(records), 1)
	assert.Assert(t, strings.Contains(records[0].attrs["statement"], "$"), "got: %v", records[0].attrs)

	for key, value := range records[0].attrs {
		assert.Assert(t, !strings.Contains(value, "secret"), "%s: %s", key, value)
	}
}

func TestLoggingTreatsCancelAsNoFailure(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	recorder := &logRecorder{}

	client, cleanup := prepareDatabaseWith(ctx, t, func(config *repo.Config) {
		config.Logger = slog.New(recorder.handler(slog.LevelInfo))
	})
	defer cleanup()

	recorder.reset()

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()

	_, err := client.AllTypesRepo().Query().All(canceledCtx)
	assert.Assert(t, err != nil)
	assert.Equal(t, len(recorder.all()), 0, "a canceled call must not be logged at info")
}

// logRecorder collects the records of a logger, with every attribute as text.
type logRecorder struct {
	mutex   sync.Mutex
	records []loggedRecord
}

type loggedRecord struct {
	level   slog.Level
	message string
	attrs   map[string]string
}

func (r *logRecorder) handler(level slog.Level) slog.Handler {
	return &recordingHandler{recorder: r, level: level}
}

func (r *logRecorder) add(record loggedRecord) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.records = append(r.records, record)
}

func (r *logRecorder) all() []loggedRecord {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	return append([]loggedRecord(nil), r.records...)
}

// reset drops what was logged so far, e.g. while the database was prepared.
func (r *logRecorder) reset() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.records = nil
}

type recordingHandler struct {
	recorder *logRecorder
	level    slog.Level
}

func (h *recordingHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *recordingHandler) Handle(_ context.Context, record slog.Record) error {
	logged := loggedRecord{
		level:   record.Level,
		message: record.Message,
		attrs:   make(map[string]string, record.NumAttrs()),
	}

	record.Attrs(func(attr slog.Attr) bool {
		logged.attrs[attr.Key] = fmt.Sprint(attr.Value.Any())
		return true
	})

	h.recorder.add(logged)

	return nil
}

func (h *recordingHandler) WithAttrs([]slog.Attr) slog.Handler {
	return h
}

func (h *recordingHandler) WithGroup(string) slog.Handler {
	return h
}
