package basic

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"som.test/gen/som"
	"som.test/gen/som/filter"
	"som.test/model"
	"som.test/gen/som/repo"
	gocmp "github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/paulmach/orb"
	sfgeom "github.com/peterstace/simplefeatures/geom"
	"github.com/twpayne/go-geom"
	"gotest.tools/v3/assert"
)

// minimalLocation returns a Location with valid minimal data for all non-pointer geo fields.
// SurrealDB requires valid geometry data even for "empty" geometries.
func minimalLocation(name string) *model.Location {
	return &model.Location{
		Name:            name,
		Point:           orb.Point{0, 0},
		LineString:      orb.LineString{{0, 0}, {1, 1}},
		Polygon:         orb.Polygon{{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0, 0}}},
		MultiPoint:      orb.MultiPoint{{0, 0}},
		MultiLineString: orb.MultiLineString{{{0, 0}, {1, 1}}},
		MultiPolygon:    orb.MultiPolygon{{{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0, 0}}}},
		Collection:      orb.Collection{orb.Point{0, 0}},

		GGPoint:           *geom.NewPointFlat(geom.XY, []float64{0, 0}),
		GGLineString:      *geom.NewLineStringFlat(geom.XY, []float64{0, 0, 1, 1}),
		GGPolygon:         *geom.NewPolygonFlat(geom.XY, []float64{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}, []int{10}),
		GGMultiPoint:      *geom.NewMultiPointFlat(geom.XY, []float64{0, 0}),
		GGMultiLineString: *geom.NewMultiLineStringFlat(geom.XY, []float64{0, 0, 1, 1}, []int{4}),
		GGMultiPolygon:    *geom.NewMultiPolygonFlat(geom.XY, []float64{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}, [][]int{{10}}),
		GGCollection:      *geom.NewGeometryCollection().MustPush(geom.NewPointFlat(geom.XY, []float64{0, 0})),

		SFPoint:           sfNewPoint(0, 0),
		SFLineString:      sfNewLineString([]float64{0, 0, 1, 1}),
		SFPolygon:         sfNewPolygon([][]float64{{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}}),
		SFMultiPoint:      sfgeom.NewMultiPoint([]sfgeom.Point{sfNewPoint(0, 0)}),
		SFMultiLineString: sfgeom.NewMultiLineString([]sfgeom.LineString{sfNewLineString([]float64{0, 0, 1, 1})}),
		SFMultiPolygon:    sfgeom.NewMultiPolygon([]sfgeom.Polygon{sfNewPolygon([][]float64{{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}})}),
		SFCollection:      sfgeom.NewGeometryCollection([]sfgeom.Geometry{sfNewPoint(0, 0).AsGeometry()}),
	}
}

func sfNewPoint(x, y float64) sfgeom.Point {
	return sfgeom.NewPoint(sfgeom.Coordinates{XY: sfgeom.XY{X: x, Y: y}})
}

func sfNewLineString(flat []float64) sfgeom.LineString {
	return sfgeom.NewLineString(sfgeom.NewSequence(flat, sfgeom.DimXY))
}

func sfNewPolygon(rings [][]float64) sfgeom.Polygon {
	lsRings := make([]sfgeom.LineString, len(rings))
	for i, ring := range rings {
		lsRings[i] = sfNewLineString(ring)
	}
	return sfgeom.NewPolygon(lsRings)
}

func TestGeoPoint(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test Point")
	loc.Point = orb.Point{1.0, 2.0}
	ptr := orb.Point{2.0, 3.0}
	loc.PointPtr = &ptr

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, &want, out, locationCmpOpts...)

	assert.Equal(t, want.Point[0], out.Point[0])
	assert.Equal(t, want.Point[1], out.Point[1])
	assert.Equal(t, (*want.PointPtr)[0], (*out.PointPtr)[0])
	assert.Equal(t, (*want.PointPtr)[1], (*out.PointPtr)[1])
}

func TestGeoLineString(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test LineString")
	loc.LineString = orb.LineString{{1.0, 2.0}, {3.0, 4.0}, {5.0, 6.0}}
	ptr := orb.LineString{{3.0, 4.0}, {5.0, 6.0}}
	loc.LineStringPtr = &ptr

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, &want, out, locationCmpOpts...)

	assert.Equal(t, len(want.LineString), len(out.LineString))
	for i := range want.LineString {
		assert.Equal(t, want.LineString[i][0], out.LineString[i][0])
		assert.Equal(t, want.LineString[i][1], out.LineString[i][1])
	}
}

func TestGeoPolygon(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test Polygon")

	// Simple square polygon (exterior ring only)
	exterior := orb.Ring{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}
	loc.Polygon = orb.Polygon{exterior}

	// Polygon with a hole
	hole := orb.Ring{{2, 2}, {8, 2}, {8, 8}, {2, 8}, {2, 2}}
	polygonWithHole := orb.Polygon{exterior, hole}
	loc.PolygonPtr = &polygonWithHole

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, &want, out, locationCmpOpts...)

	// Verify polygon structure
	assert.Equal(t, len(want.Polygon), len(out.Polygon))
	assert.Equal(t, len((*want.PolygonPtr)), len((*out.PolygonPtr)))
}

func TestGeoMultiTypes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test Multi Types")

	loc.MultiPoint = orb.MultiPoint{{1, 2}, {3, 4}, {5, 6}}
	loc.MultiLineString = orb.MultiLineString{
		{{0, 0}, {1, 1}},
		{{2, 2}, {3, 3}, {4, 4}},
	}
	loc.MultiPolygon = orb.MultiPolygon{
		{{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0, 0}}},
		{{{2, 2}, {3, 2}, {3, 3}, {2, 3}, {2, 2}}},
	}

	multiPointPtr := orb.MultiPoint{{10, 20}, {30, 40}}
	loc.MultiPointPtr = &multiPointPtr

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, &want, out, locationCmpOpts...)

	assert.Equal(t, len(want.MultiPoint), len(out.MultiPoint))
	assert.Equal(t, len(want.MultiLineString), len(out.MultiLineString))
	assert.Equal(t, len(want.MultiPolygon), len(out.MultiPolygon))
}

func TestGeoCollection(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test Collection")

	loc.Collection = orb.Collection{
		orb.Point{1, 2},
		orb.LineString{{3, 4}, {5, 6}},
		orb.Polygon{{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0, 0}}},
		orb.MultiPoint{{7, 8}, {9, 10}},
		orb.MultiLineString{{{0, 0}, {1, 1}}, {{2, 2}, {3, 3}}},
		orb.MultiPolygon{{{{0, 0}, {2, 0}, {2, 2}, {0, 2}, {0, 0}}}},
		orb.Collection{orb.Point{11, 12}},
	}

	loc.GGCollection = *geom.NewGeometryCollection().MustPush(
		geom.NewPointFlat(geom.XY, []float64{1, 2}),
		geom.NewLineStringFlat(geom.XY, []float64{3, 4, 5, 6}),
		geom.NewPolygonFlat(geom.XY, []float64{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}, []int{10}),
		geom.NewMultiPointFlat(geom.XY, []float64{7, 8, 9, 10}),
		geom.NewMultiLineStringFlat(geom.XY, []float64{0, 0, 1, 1, 2, 2, 3, 3}, []int{4, 8}),
		geom.NewMultiPolygonFlat(geom.XY, []float64{0, 0, 2, 0, 2, 2, 0, 2, 0, 0}, [][]int{{10}}),
		geom.NewGeometryCollection().MustPush(geom.NewPointFlat(geom.XY, []float64{11, 12})),
	)

	loc.SFCollection = sfgeom.NewGeometryCollection([]sfgeom.Geometry{
		sfNewPoint(1, 2).AsGeometry(),
		sfNewLineString([]float64{3, 4, 5, 6}).AsGeometry(),
		sfNewPolygon([][]float64{{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}}).AsGeometry(),
		sfgeom.NewMultiPoint([]sfgeom.Point{sfNewPoint(7, 8), sfNewPoint(9, 10)}).AsGeometry(),
		sfgeom.NewMultiLineString([]sfgeom.LineString{
			sfNewLineString([]float64{0, 0, 1, 1}),
			sfNewLineString([]float64{2, 2, 3, 3}),
		}).AsGeometry(),
		sfgeom.NewMultiPolygon([]sfgeom.Polygon{
			sfNewPolygon([][]float64{{0, 0, 2, 0, 2, 2, 0, 2, 0, 0}}),
		}).AsGeometry(),
		sfgeom.NewGeometryCollection([]sfgeom.Geometry{sfNewPoint(11, 12).AsGeometry()}).AsGeometry(),
	})

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, &want, out, locationCmpOpts...)

	assert.Equal(t, len(want.Collection), len(out.Collection))
	assert.Equal(t, want.GGCollection.NumGeoms(), out.GGCollection.NumGeoms())
	assert.Equal(t, want.SFCollection.NumGeometries(), out.SFCollection.NumGeometries())
}

func TestGeoNilPointers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test Nil Pointers")
	loc.PointPtr = nil
	loc.LineStringPtr = nil
	loc.PolygonPtr = nil
	loc.MultiPointPtr = nil
	loc.GGPointPtr = nil
	loc.GGLineStringPtr = nil
	loc.GGPolygonPtr = nil
	loc.GGMultiPointPtr = nil
	loc.SFPointPtr = nil
	loc.SFLineStringPtr = nil
	loc.SFPolygonPtr = nil
	loc.SFMultiPointPtr = nil

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, &want, out, locationCmpOpts...)
}

func TestGeoAllTypes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	pointPtr := orb.Point{100, 200}
	lineStringPtr := orb.LineString{{10, 20}, {30, 40}}
	polygonPtr := orb.Polygon{{{0, 0}, {5, 0}, {5, 5}, {0, 5}, {0, 0}}}
	multiPointPtr := orb.MultiPoint{{1, 1}, {2, 2}}

	ggPointPtr := geom.NewPointFlat(geom.XY, []float64{100, 200})
	ggLineStringPtr := geom.NewLineStringFlat(geom.XY, []float64{10, 20, 30, 40})
	ggPolygonPtr := geom.NewPolygonFlat(geom.XY, []float64{0, 0, 5, 0, 5, 5, 0, 5, 0, 0}, []int{10})
	ggMultiPointPtr := geom.NewMultiPointFlat(geom.XY, []float64{1, 1, 2, 2})

	sfPointPtr := sfNewPoint(100, 200)
	sfLineStringPtr := sfNewLineString([]float64{10, 20, 30, 40})
	sfPolygonPtr := sfNewPolygon([][]float64{{0, 0, 5, 0, 5, 5, 0, 5, 0, 0}})
	sfMultiPointPtr := sfgeom.NewMultiPoint([]sfgeom.Point{sfNewPoint(1, 1), sfNewPoint(2, 2)})

	loc := &model.Location{
		Name:            "Full Location Test",
		Point:           orb.Point{1.5, 2.5},
		PointPtr:        &pointPtr,
		LineString:      orb.LineString{{0, 0}, {1, 1}, {2, 2}},
		LineStringPtr:   &lineStringPtr,
		Polygon:         orb.Polygon{{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}},
		PolygonPtr:      &polygonPtr,
		MultiPoint:      orb.MultiPoint{{0, 0}, {5, 5}, {10, 10}},
		MultiPointPtr:   &multiPointPtr,
		MultiLineString: orb.MultiLineString{{{0, 0}, {1, 1}}, {{2, 2}, {3, 3}}},
		MultiPolygon: orb.MultiPolygon{
			{{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0, 0}}},
		},
		Collection: orb.Collection{
			orb.Point{50, 50},
			orb.LineString{{60, 60}, {70, 70}},
		},

		GGPoint:           *geom.NewPointFlat(geom.XY, []float64{1.5, 2.5}),
		GGPointPtr:        ggPointPtr,
		GGLineString:      *geom.NewLineStringFlat(geom.XY, []float64{0, 0, 1, 1, 2, 2}),
		GGLineStringPtr:   ggLineStringPtr,
		GGPolygon:         *geom.NewPolygonFlat(geom.XY, []float64{0, 0, 10, 0, 10, 10, 0, 10, 0, 0}, []int{10}),
		GGPolygonPtr:      ggPolygonPtr,
		GGMultiPoint:      *geom.NewMultiPointFlat(geom.XY, []float64{0, 0, 5, 5, 10, 10}),
		GGMultiPointPtr:   ggMultiPointPtr,
		GGMultiLineString: *geom.NewMultiLineStringFlat(geom.XY, []float64{0, 0, 1, 1, 2, 2, 3, 3}, []int{4, 8}),
		GGMultiPolygon:    *geom.NewMultiPolygonFlat(geom.XY, []float64{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}, [][]int{{10}}),
		GGCollection:      *geom.NewGeometryCollection().MustPush(geom.NewPointFlat(geom.XY, []float64{0, 0})),

		SFPoint:           sfNewPoint(1.5, 2.5),
		SFPointPtr:        &sfPointPtr,
		SFLineString:      sfNewLineString([]float64{0, 0, 1, 1, 2, 2}),
		SFLineStringPtr:   &sfLineStringPtr,
		SFPolygon:         sfNewPolygon([][]float64{{0, 0, 10, 0, 10, 10, 0, 10, 0, 0}}),
		SFPolygonPtr:      &sfPolygonPtr,
		SFMultiPoint:      sfgeom.NewMultiPoint([]sfgeom.Point{sfNewPoint(0, 0), sfNewPoint(5, 5), sfNewPoint(10, 10)}),
		SFMultiPointPtr:   &sfMultiPointPtr,
		SFMultiLineString: sfgeom.NewMultiLineString([]sfgeom.LineString{sfNewLineString([]float64{0, 0, 1, 1}), sfNewLineString([]float64{2, 2, 3, 3})}),
		SFMultiPolygon:    sfgeom.NewMultiPolygon([]sfgeom.Polygon{sfNewPolygon([][]float64{{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}})}),
		SFCollection:      sfgeom.NewGeometryCollection([]sfgeom.Geometry{sfNewPoint(0, 0).AsGeometry()}),
	}

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, &want, out, locationCmpOpts...)
}

// go-geom specific tests

func TestGoGeomPoint(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	wantPoint := geom.NewPointFlat(geom.XY, []float64{1.0, 2.0})
	wantPointPtr := geom.NewPointFlat(geom.XY, []float64{2.0, 3.0})

	loc := minimalLocation("Test GoGeom Point")
	loc.GGPoint = *wantPoint
	loc.GGPointPtr = wantPointPtr

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, wantPoint, &out.GGPoint, locationCmpOpts...)
	assert.Assert(t, out.GGPointPtr != nil)
	assert.DeepEqual(t, wantPointPtr, out.GGPointPtr, locationCmpOpts...)
}

func TestGoGeomLineString(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	wantLine := geom.NewLineStringFlat(geom.XY, []float64{1, 2, 3, 4, 5, 6})
	wantLinePtr := geom.NewLineStringFlat(geom.XY, []float64{3, 4, 5, 6})

	loc := minimalLocation("Test GoGeom LineString")
	loc.GGLineString = *wantLine
	loc.GGLineStringPtr = wantLinePtr

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, wantLine, &out.GGLineString, locationCmpOpts...)
	assert.Assert(t, out.GGLineStringPtr != nil)
	assert.DeepEqual(t, wantLinePtr, out.GGLineStringPtr, locationCmpOpts...)
}

func TestGoGeomPolygon(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	square := []float64{0, 0, 10, 0, 10, 10, 0, 10, 0, 0}
	hole := []float64{2, 2, 8, 2, 8, 8, 2, 8, 2, 2}

	wantPolygon := geom.NewPolygonFlat(geom.XY, square, []int{10})
	wantWithHole := geom.NewPolygonFlat(geom.XY, slices.Concat(square, hole), []int{10, 20})

	loc := minimalLocation("Test GoGeom Polygon")
	loc.GGPolygon = *wantPolygon
	loc.GGPolygonPtr = wantWithHole

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, wantPolygon, &out.GGPolygon, locationCmpOpts...)
	assert.Assert(t, out.GGPolygonPtr != nil)
	assert.DeepEqual(t, wantWithHole, out.GGPolygonPtr, locationCmpOpts...)
	assert.Equal(t, 2, out.GGPolygonPtr.NumLinearRings())
}

func TestGoGeomMultiTypes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	wantMultiPoint := geom.NewMultiPointFlat(geom.XY, []float64{1, 2, 3, 4, 5, 6})
	wantMultiLine := geom.NewMultiLineStringFlat(geom.XY,
		[]float64{0, 0, 1, 1, 2, 2, 3, 3, 4, 4},
		[]int{4, 10},
	)
	wantMultiPolygon := geom.NewMultiPolygonFlat(geom.XY,
		[]float64{0, 0, 1, 0, 1, 1, 0, 1, 0, 0, 2, 2, 3, 2, 3, 3, 2, 3, 2, 2},
		[][]int{{10}, {20}},
	)
	wantMultiPointPtr := geom.NewMultiPointFlat(geom.XY, []float64{10, 20, 30, 40})

	loc := minimalLocation("Test GoGeom Multi Types")
	loc.GGMultiPoint = *wantMultiPoint
	loc.GGMultiLineString = *wantMultiLine
	loc.GGMultiPolygon = *wantMultiPolygon
	loc.GGMultiPointPtr = wantMultiPointPtr

	out := createAndReadLocation(ctx, t, client, loc)

	assert.DeepEqual(t, wantMultiPoint, &out.GGMultiPoint, locationCmpOpts...)
	assert.DeepEqual(t, wantMultiLine, &out.GGMultiLineString, locationCmpOpts...)
	assert.DeepEqual(t, wantMultiPolygon, &out.GGMultiPolygon, locationCmpOpts...)
	assert.Assert(t, out.GGMultiPointPtr != nil)
	assert.DeepEqual(t, wantMultiPointPtr, out.GGMultiPointPtr, locationCmpOpts...)
}

// createAndReadLocation stores the location and reads it back. Create replaces
// the given location with the stored record, so expected values must be kept
// in separate variables and never be read from the location after this call.
func createAndReadLocation(ctx context.Context, t *testing.T, client repo.Client, loc *model.Location) *model.Location {
	t.Helper()

	if err := client.LocationRepo().Create(ctx, loc); err != nil {
		t.Fatal(err)
	}

	out, exists, err := client.LocationRepo().Read(ctx, string(loc.ID()))
	if err != nil {
		t.Fatal(err)
	}

	if !exists {
		t.Fatal("location not found")
	}

	return out
}

// locationCmpOpts compares Location records by value. go-geom and
// simplefeatures keep their coordinates unexported, so their geometries are
// compared through comparers instead of being skipped.
var locationCmpOpts = []gocmp.Option{
	cmpopts.IgnoreUnexported(som.Node[som.ULID]{}, som.Timestamps{}),

	goGeomComparer[geom.Point](),
	goGeomComparer[geom.LineString](),
	goGeomComparer[geom.Polygon](),
	goGeomComparer[geom.MultiPoint](),
	goGeomComparer[geom.MultiLineString](),
	goGeomComparer[geom.MultiPolygon](),
	goGeomComparer[geom.GeometryCollection](),

	sfComparer[sfgeom.Point](),
	sfComparer[sfgeom.LineString](),
	sfComparer[sfgeom.Polygon](),
	sfComparer[sfgeom.MultiPoint](),
	sfComparer[sfgeom.MultiLineString](),
	sfComparer[sfgeom.MultiPolygon](),
	sfComparer[sfgeom.GeometryCollection](),
}

// goGeomComparer compares go-geom geometries by their coordinates and the
// boundaries of their parts.
func goGeomComparer[G any, P interface {
	*G
	geom.T
}]() gocmp.Option {
	return gocmp.Comparer(func(left, right G) bool {
		return goGeomEqual(P(&left), P(&right))
	})
}

// goGeomEqual reports whether both geometries are of the same type and have
// the same coordinates and part boundaries. A collection has no coordinates of
// its own, so its geometries are compared one by one.
func goGeomEqual(left, right geom.T) bool {
	if reflect.TypeOf(left) != reflect.TypeOf(right) {
		return false
	}

	if leftCollection, isCollection := left.(*geom.GeometryCollection); isCollection {
		return goGeomCollectionEqual(leftCollection, right.(*geom.GeometryCollection))
	}

	return slices.Equal(left.FlatCoords(), right.FlatCoords()) &&
		slices.Equal(left.Ends(), right.Ends()) &&
		slices.EqualFunc(left.Endss(), right.Endss(), slices.Equal[[]int])
}

func goGeomCollectionEqual(left, right *geom.GeometryCollection) bool {
	if left.NumGeoms() != right.NumGeoms() {
		return false
	}

	for index := range left.NumGeoms() {
		if !goGeomEqual(left.Geom(index), right.Geom(index)) {
			return false
		}
	}

	return true
}

// sfComparer compares simplefeatures geometries by their exact coordinates.
func sfComparer[G interface{ AsGeometry() sfgeom.Geometry }]() gocmp.Option {
	return gocmp.Comparer(func(left, right G) bool {
		return sfgeom.ExactEquals(left.AsGeometry(), right.AsGeometry())
	})
}

// simplefeatures specific tests

func TestSFPoint(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test SF Point")
	loc.SFPoint = sfNewPoint(1.0, 2.0)
	ptr := sfNewPoint(2.0, 3.0)
	loc.SFPointPtr = &ptr

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	inXY, _ := want.SFPoint.XY()
	outXY, _ := out.SFPoint.XY()
	assert.Equal(t, inXY.X, outXY.X)
	assert.Equal(t, inXY.Y, outXY.Y)
	assert.Check(t, out.SFPointPtr != nil)
	inPtrXY, _ := want.SFPointPtr.XY()
	outPtrXY, _ := out.SFPointPtr.XY()
	assert.Equal(t, inPtrXY.X, outPtrXY.X)
	assert.Equal(t, inPtrXY.Y, outPtrXY.Y)
}

func TestSFLineString(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test SF LineString")
	loc.SFLineString = sfNewLineString([]float64{1, 2, 3, 4, 5, 6})
	ptr := sfNewLineString([]float64{3, 4, 5, 6})
	loc.SFLineStringPtr = &ptr

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.Equal(t, want.SFLineString.Coordinates().Length(), out.SFLineString.Coordinates().Length())
	assert.Check(t, out.SFLineStringPtr != nil)
	assert.Equal(t, want.SFLineStringPtr.Coordinates().Length(), out.SFLineStringPtr.Coordinates().Length())
}

func TestSFPolygon(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test SF Polygon")
	loc.SFPolygon = sfNewPolygon([][]float64{{0, 0, 10, 0, 10, 10, 0, 10, 0, 0}})

	// Polygon with hole
	polyWithHole := sfNewPolygon([][]float64{
		{0, 0, 10, 0, 10, 10, 0, 10, 0, 0},
		{2, 2, 8, 2, 8, 8, 2, 8, 2, 2},
	})
	loc.SFPolygonPtr = &polyWithHole

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.Equal(t, want.SFPolygon.ExteriorRing().Coordinates().Length(), out.SFPolygon.ExteriorRing().Coordinates().Length())
	assert.Check(t, out.SFPolygonPtr != nil)
	assert.Equal(t, want.SFPolygonPtr.NumInteriorRings(), out.SFPolygonPtr.NumInteriorRings())
}

func TestSFMultiTypes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test SF Multi Types")
	loc.SFMultiPoint = sfgeom.NewMultiPoint([]sfgeom.Point{
		sfNewPoint(1, 2), sfNewPoint(3, 4), sfNewPoint(5, 6),
	})
	loc.SFMultiLineString = sfgeom.NewMultiLineString([]sfgeom.LineString{
		sfNewLineString([]float64{0, 0, 1, 1}),
		sfNewLineString([]float64{2, 2, 3, 3, 4, 4}),
	})
	loc.SFMultiPolygon = sfgeom.NewMultiPolygon([]sfgeom.Polygon{
		sfNewPolygon([][]float64{{0, 0, 1, 0, 1, 1, 0, 1, 0, 0}}),
		sfNewPolygon([][]float64{{2, 2, 3, 2, 3, 3, 2, 3, 2, 2}}),
	})

	sfMultiPointPtr := sfgeom.NewMultiPoint([]sfgeom.Point{sfNewPoint(10, 20), sfNewPoint(30, 40)})
	loc.SFMultiPointPtr = &sfMultiPointPtr

	want := *loc

	out := createAndReadLocation(ctx, t, client, loc)

	assert.Equal(t, want.SFMultiPoint.NumPoints(), out.SFMultiPoint.NumPoints())
	assert.Equal(t, want.SFMultiLineString.NumLineStrings(), out.SFMultiLineString.NumLineStrings())
	assert.Equal(t, want.SFMultiPolygon.NumPolygons(), out.SFMultiPolygon.NumPolygons())
	assert.Check(t, out.SFMultiPointPtr != nil)
	assert.Equal(t, want.SFMultiPointPtr.NumPoints(), out.SFMultiPointPtr.NumPoints())
}

func TestGeoFilters(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	client, cleanup := prepareDatabase(ctx, t)
	defer cleanup()

	loc := minimalLocation("Test Filters")
	linePtr := orb.LineString{{0, 0}, {1, 1}}
	loc.LineStringPtr = &linePtr

	if err := client.LocationRepo().Create(ctx, loc); err != nil {
		t.Fatal(err)
	}

	orbArea := orb.Polygon{{{-1, -1}, {2, -1}, {2, 2}, {-1, 2}, {-1, -1}}}
	orbCrossing := orb.LineString{{0, 1}, {1, 0}}
	orbFarArea := orb.Polygon{{{10, 10}, {11, 10}, {11, 11}, {10, 11}, {10, 10}}}
	orbBound := orb.Bound{Min: orb.Point{-1, -1}, Max: orb.Point{2, 2}}
	orbRing := orb.Ring{{-1, -1}, {2, -1}, {2, 2}, {-1, 2}, {-1, -1}}
	sfEnvelope := sfgeom.NewEnvelope(sfgeom.XY{X: -1, Y: -1}, sfgeom.XY{X: 2, Y: 2})
	sfFarEnvelope := sfgeom.NewEnvelope(sfgeom.XY{X: 10, Y: 10}, sfgeom.XY{X: 11, Y: 11})
	ggArea := geom.NewPolygonFlat(geom.XY, []float64{-1, -1, 2, -1, 2, 2, -1, 2, -1, -1}, []int{10})
	sfArea := sfNewPolygon([][]float64{{-1, -1, 2, -1, 2, 2, -1, 2, -1, -1}})

	query := client.LocationRepo().Query

	expected := map[string]struct {
		count func() (int, error)
		want  int
	}{
		"orb inside": {
			count: func() (int, error) {
				return query().Where(filter.Location.Polygon.Inside(orbArea)).Count(ctx)
			},
			want: 1,
		},
		"orb outside": {
			count: func() (int, error) {
				return query().Where(filter.Location.Polygon.Outside(orbArea)).Count(ctx)
			},
			want: 0,
		},
		"orb intersects": {
			count: func() (int, error) {
				return query().Where(filter.Location.LineString.Intersects(orbCrossing)).Count(ctx)
			},
			want: 1,
		},
		"orb ptr intersects": {
			count: func() (int, error) {
				return query().Where(filter.Location.LineStringPtr.Intersects(orbCrossing)).Count(ctx)
			},
			want: 1,
		},
		"orb point inside polygon": {
			count: func() (int, error) {
				return query().Where(filter.Location.Point.Inside(orbArea)).Count(ctx)
			},
			want: 1,
		},
		"orb point inside distant polygon": {
			count: func() (int, error) {
				return query().Where(filter.Location.Point.Inside(orbFarArea)).Count(ctx)
			},
			want: 0,
		},
		"orb point inside bound": {
			count: func() (int, error) {
				return query().Where(filter.Location.Point.Inside(orbBound)).Count(ctx)
			},
			want: 1,
		},
		"orb point inside ring": {
			count: func() (int, error) {
				return query().Where(filter.Location.Point.Inside(orbRing)).Count(ctx)
			},
			want: 1,
		},
		"orb polygon contains point": {
			count: func() (int, error) {
				return query().Where(filter.Location.Polygon.Contains(orb.Point{0.5, 0.5})).Count(ctx)
			},
			want: 1,
		},
		"orb polygon contains distant point": {
			count: func() (int, error) {
				return query().Where(filter.Location.Polygon.Contains(orb.Point{10.5, 10.5})).Count(ctx)
			},
			want: 0,
		},
		"go-geom point inside polygon": {
			count: func() (int, error) {
				return query().Where(filter.Location.GGPoint.Inside(ggArea)).Count(ctx)
			},
			want: 1,
		},
		"simplefeatures point inside polygon": {
			count: func() (int, error) {
				return query().Where(filter.Location.SFPoint.Inside(sfArea)).Count(ctx)
			},
			want: 1,
		},
		"simplefeatures point inside envelope": {
			count: func() (int, error) {
				return query().Where(filter.Location.SFPoint.Inside(sfEnvelope)).Count(ctx)
			},
			want: 1,
		},
		"simplefeatures point inside distant envelope": {
			count: func() (int, error) {
				return query().Where(filter.Location.SFPoint.Inside(sfFarEnvelope)).Count(ctx)
			},
			want: 0,
		},
		"go-geom inside": {
			count: func() (int, error) {
				return query().Where(filter.Location.GGPolygon.Inside(ggArea)).Count(ctx)
			},
			want: 1,
		},
		"simplefeatures inside": {
			count: func() (int, error) {
				return query().Where(filter.Location.SFPolygon.Inside(sfArea)).Count(ctx)
			},
			want: 1,
		},
	}

	for name, check := range expected {
		count, err := check.count()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		assert.Equal(t, check.want, count, name)
	}
}
