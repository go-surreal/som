package cbor

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
)

func TestReadFieldsMatchesMapDecoding(t *testing.T) {
	values := map[string]any{
		"empty":   map[string]any{},
		"flat":    map[string]any{"name": "som", "count": 3, "negative": -1_000_000},
		"numbers": map[string]any{"small": 23, "byte": 255, "short": 65_535, "int": math.MaxUint32, "long": uint64(math.MaxUint64), "float": 1.5, "half": float32(0.25)},
		"simple":  map[string]any{"true": true, "false": false, "null": nil},
		"bytes":   map[string]any{"data": []byte{1, 2, 3}, "long": bytes.Repeat([]byte{7}, 300)},
		"nested": map[string]any{
			"list":   []any{1, "two", []any{3, map[string]any{"four": 4}}},
			"object": map[string]any{"inner": map[string]any{"deep": []any{}}},
			"after":  "value",
		},
		"tagged": map[string]any{"time": cbor.Tag{Number: 12, Content: []any{int64(1700000000), 5}}, "after": 1},
		"stamp":  map[string]any{"at": time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)},
	}

	for name, value := range values {
		t.Run(name, func(t *testing.T) {
			encoded, err := Marshal(value)
			if err != nil {
				t.Fatal(err)
			}

			assertFieldsMatch(t, encoded)
		})
	}
}

func TestReadFieldsIndefiniteLengths(t *testing.T) {
	encoded := []byte{
		0xbf,                        // indefinite map
		0x61, 'a', 0x9f, 0x01, 0x9f, 0x02, 0xff, 0x82, 0x03, 0x04, 0xff, // "a": [_ 1, [_ 2], [3, 4]]
		0x61, 'b', 0x5f, 0x41, 0x01, 0x42, 0x02, 0x03, 0xff, // "b": (_ h'01', h'0203')
		0x61, 'c', 0xbf, 0x61, 'x', 0xc1, 0x01, 0xff, // "c": {_ "x": 1(1)}
		0xff,
	}

	assertFieldsMatch(t, encoded)
}

func TestReadFieldsAbsentRecord(t *testing.T) {
	for name, encoded := range map[string][]byte{
		"none":      {0xc6, 0xf6},
		"null":      {0xf6},
		"undefined": {0xf7},
	} {
		t.Run(name, func(t *testing.T) {
			fields := ReadFields(encoded)

			if fields.Next() {
				t.Fatalf("expected no entries, got key %q", fields.Key())
			}

			if err := fields.Err(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestReadFieldsRejectsMalformedData(t *testing.T) {
	for name, encoded := range map[string][]byte{
		"empty":            {},
		"not a map":        {0x82, 0x01, 0x02},
		"integer key":      {0xa1, 0x01, 0x02},
		"truncated key":    {0xa1, 0x63, 'a'},
		"truncated value":  {0xa1, 0x61, 'a', 0x82, 0x01},
		"truncated string": {0xa1, 0x61, 'a', 0x65, 'x'},
		"missing break":    {0xa1, 0x61, 'a', 0x9f, 0x01},
		"stray break":      {0xa1, 0x61, 'a', 0xff},
		"reserved info":    {0xa1, 0x61, 'a', 0x1c},
		"huge array":       {0xa1, 0x61, 'a', 0x9b, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		"huge map":         {0xa1, 0x61, 'a', 0xbb, 0x7f, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		"too many entries": {0xa3, 0x61, 'a', 0x01},
	} {
		t.Run(name, func(t *testing.T) {
			fields := ReadFields(encoded)

			for fields.Next() {
			}

			if fields.Err() == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestReadFieldsDeepNesting(t *testing.T) {
	const depth = 30

	value := any("leaf")

	for range depth {
		value = []any{value}
	}

	encoded, err := Marshal(map[string]any{"deep": value, "after": true})
	if err != nil {
		t.Fatal(err)
	}

	assertFieldsMatch(t, encoded)
}

func TestReadFieldsAllocations(t *testing.T) {
	encoded, err := Marshal(map[string]any{
		"name":   "som",
		"nested": map[string]any{"list": []any{1, 2, []any{3}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	allocations := testing.AllocsPerRun(100, func() {
		fields := ReadFields(encoded)

		for fields.Next() {
		}
	})

	if allocations != 0 {
		t.Fatalf("expected no allocations, got %v", allocations)
	}
}

func assertFieldsMatch(t *testing.T, encoded []byte) {
	t.Helper()

	var expected map[string]cbor.RawMessage

	if err := Unmarshal(encoded, &expected); err != nil {
		t.Fatal(err)
	}

	fields := ReadFields(encoded)
	seen := 0

	for fields.Next() {
		key := string(fields.Key())

		want, ok := expected[key]
		if !ok {
			t.Fatalf("unexpected key %q", key)
		}

		if !bytes.Equal(fields.Value(), want) {
			t.Fatalf("value of %q: got %x, want %x", key, fields.Value(), []byte(want))
		}

		seen++
	}

	if err := fields.Err(); err != nil {
		t.Fatal(err)
	}

	if seen != len(expected) {
		t.Fatalf("read %d entries, want %d", seen, len(expected))
	}
}
