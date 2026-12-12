package allocbudget

import (
	"context"
	"errors"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

var errLiveUnsupported = errors.New("the fake database does not support live queries")

// fakeDatabase answers every query with the same response, so that a query
// runs without a database and only the work of som itself is measured.
type fakeDatabase struct {
	response []byte
}

func (d *fakeDatabase) Query(context.Context, string, map[string]any) ([]byte, error) {
	return d.response, nil
}

func (d *fakeDatabase) Live(context.Context, string, map[string]any) (<-chan []byte, error) {
	return nil, errLiveUnsupported
}

// statementResult is the result of a single statement, as the database
// returns it for a query.
type statementResult struct {
	Result []cbor.RawMessage `cbor:"result"`
	Status string            `cbor:"status"`
}

// cborMarshaler is a record that encodes itself the way the database
// returns it.
type cborMarshaler interface {
	MarshalCBOR() ([]byte, error)
}

// respondWith encodes the response of a query that returns the given values.
func respondWith[V any](t *testing.T, values ...V) []byte {
	t.Helper()

	results := make([]cbor.RawMessage, 0, len(values))

	for _, value := range values {
		encoded, err := encode(value)
		if err != nil {
			t.Fatalf("could not encode a result value: %v", err)
		}

		results = append(results, encoded)
	}

	response, err := cbor.Marshal([]statementResult{{Result: results, Status: "OK"}})
	if err != nil {
		t.Fatalf("could not encode the response: %v", err)
	}

	return response
}

func encode(value any) ([]byte, error) {
	if marshaler, isMarshaler := value.(cborMarshaler); isMarshaler {
		return marshaler.MarshalCBOR()
	}

	return cbor.Marshal(value)
}
