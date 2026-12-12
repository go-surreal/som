package basic

import (
	"strings"
	"sync"
	"testing"
	"time"

	"gotest.tools/v3/assert"
	"som.test/gen/som/by"
	"som.test/gen/som/filter"
	"som.test/gen/som/repo"
	"som.test/gen/som/with"
)

// A query is a value: every query derived from it is independent, so a base
// query can be shared and refined in several directions.

func TestQueryReuseWhere(t *testing.T) {
	t.Parallel()

	client := &repo.ClientImpl{}

	// Three filters and then one more leave the filter slice with spare
	// capacity, which is what a shared backing array needs to be overwritten.
	base := client.AllTypesRepo().Query().
		Where(
			filter.AllTypes.FieldString.Equal("a"),
			filter.AllTypes.FieldString.Equal("b"),
			filter.AllTypes.FieldString.Equal("c"),
		).
		Where(filter.AllTypes.FieldString.Equal("d"))

	first := base.Where(filter.AllTypes.FieldString.Equal("first"))
	second := base.Where(filter.AllTypes.FieldString.Equal("second"))

	assertBound(t, first.DescribeWithVars(), "first", "second")
	assertBound(t, second.DescribeWithVars(), "second", "first")
	assertBound(t, base.DescribeWithVars(), "d", "first")
	assertBound(t, base.DescribeWithVars(), "d", "second")
}

func TestQueryReuseOrder(t *testing.T) {
	t.Parallel()

	client := &repo.ClientImpl{}

	base := client.AllTypesRepo().Query().
		Order(
			by.AllTypes.FieldString.Asc(),
			by.AllTypes.FieldInt.Asc(),
			by.AllTypes.FieldBool.Asc(),
			by.AllTypes.FieldFloat64.Asc(),
		).
		Order(by.AllTypes.FieldFloat32.Asc())

	first := base.Order(by.AllTypes.FieldTime.Desc())
	second := base.Order(by.AllTypes.FieldDuration.Desc())

	assert.Check(t, strings.Contains(first.Describe(), "field_time DESC"))
	assert.Check(t, !strings.Contains(first.Describe(), "field_duration"))
	assert.Check(t, strings.Contains(second.Describe(), "field_duration DESC"))
	assert.Check(t, !strings.Contains(second.Describe(), "field_time"))
}

func TestQueryReuseFetch(t *testing.T) {
	t.Parallel()

	client := &repo.ClientImpl{}

	base := client.AllTypesRepo().Query().
		Fetch(
			with.AllTypes.FieldNode(),
			with.AllTypes.FieldNodePtr(),
			with.AllTypes.FieldNodeSlice(),
			with.AllTypes.FieldNodePtrSlice(),
		).
		Fetch(with.AllTypes.FieldNode())

	first := base.Fetch(with.AllTypes.FieldNodePtrSlicePtr())

	assert.Check(t, strings.Contains(first.Describe(), "field_node_ptr_slice_ptr"))
	assert.Check(t, !strings.Contains(base.Describe(), "field_node_ptr_slice_ptr"))

	second := base.Fetch(with.AllTypes.FieldNodePtr())

	assert.Check(t, strings.Contains(first.Describe(), "field_node_ptr_slice_ptr"))
	assert.Check(t, !strings.Contains(second.Describe(), "field_node_ptr_slice_ptr"))
}

func TestQueryReuseVersion(t *testing.T) {
	t.Parallel()

	client := &repo.ClientImpl{}

	base := client.AllTypesRepo().Query().
		Where(filter.AllTypes.FieldString.Equal("a"))

	earlier := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	later := time.Date(2002, 2, 2, 0, 0, 0, 0, time.UTC)

	first := base.Version(earlier)
	second := base.Version(later)

	assertBound(t, first.DescribeWithVars(), "2001", "2002")
	assertBound(t, second.DescribeWithVars(), "2002", "2001")
}

func TestQueryReuseSearch(t *testing.T) {
	t.Parallel()

	client := &repo.ClientImpl{}

	base := client.AllTypesRepo().Query().
		Where(filter.AllTypes.FieldString.Equal("a"))

	first := base.Search(filter.AllTypes.FieldString.Matches("quick fox"))
	second := base.Search(filter.AllTypes.FieldString.Matches("lazy dog"))

	assertBound(t, first.DescribeWithVars(), "quick fox", "lazy dog")
	assertBound(t, second.DescribeWithVars(), "lazy dog", "quick fox")
}

// Building a query binds its variables into a map of its own, so the same
// query can be run from several goroutines at once. Under -race, a shared map
// is reported here.
func TestQueryReuseConcurrentBuild(t *testing.T) {
	t.Parallel()

	client := &repo.ClientImpl{}

	base := client.AllTypesRepo().Query().
		Where(
			filter.AllTypes.FieldString.Equal("a"),
			filter.AllTypes.FieldInt.GreaterThan(1),
		)

	want := base.DescribeWithVars()

	var group sync.WaitGroup

	for range 16 {
		group.Go(func() {
			for range 100 {
				assert.Check(t, base.DescribeWithVars() == want)
			}
		})
	}

	group.Wait()
}

func assertBound(t *testing.T, described, want, unwanted string) {
	t.Helper()

	assert.Check(t, strings.Contains(described, want), "want %q in: %s", want, described)
	assert.Check(t, !strings.Contains(described, unwanted), "want no %q in: %s", unwanted, described)
}
