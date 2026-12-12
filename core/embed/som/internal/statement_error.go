//go:build embed

package internal

// StatementError is a failure of a statement sent to the database, together
// with that statement. The statement holds placeholders for the bound
// variables, but never their values, so it is safe to inspect. It only shows up
// in the error message when detailed errors are enabled, since it may still
// contain values that the statement was built with literally, e.g. the record
// id of a CREATE or the terms of a full-text search.
type StatementError struct {
	// Statement is the statement that failed.
	Statement string

	// Err is the error the statement failed with.
	Err error

	detailed bool
}

// NewStatementError wraps err with the statement it was caused by. With
// detailed set, the statement becomes part of the error message.
func NewStatementError(statement string, err error, detailed bool) *StatementError {
	return &StatementError{
		Statement: statement,
		Err:       err,
		detailed:  detailed,
	}
}

func (e *StatementError) Error() string {
	if !e.detailed {
		return e.Err.Error()
	}

	return e.Err.Error() + " [statement: " + e.Statement + "]"
}

func (e *StatementError) Unwrap() error {
	return e.Err
}
