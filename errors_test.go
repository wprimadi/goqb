package goqb

import (
	"errors"
	"fmt"
	"testing"
)

func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		sentinel error
	}{
		{"ErrNoTable", fmt.Errorf("%w: test", ErrNoTable), ErrNoTable},
		{"ErrEmptyData", fmt.Errorf("%w: test", ErrEmptyData), ErrEmptyData},
		{"ErrUnsafeIdentifier", fmt.Errorf("%w: test", ErrUnsafeIdentifier), ErrUnsafeIdentifier},
		{"ErrInvalidDest", fmt.Errorf("%w: test", ErrInvalidDest), ErrInvalidDest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, tt.sentinel) {
				t.Errorf("expected errors.Is to match %v", tt.sentinel)
			}
		})
	}
}

func TestQueryErrorFormat(t *testing.T) {
	inner := fmt.Errorf("connection refused")
	qErr := newQueryError("SELECT", "users", "SELECT * FROM users", inner)

	msg := qErr.Error()
	if msg == "" {
		t.Fatal("expected non-empty error message")
	}

	// Should contain op, table, and inner error
	expected := "goqb: [SELECT] users: connection refused (query: SELECT * FROM users)"
	if msg != expected {
		t.Errorf("expected %q, got %q", expected, msg)
	}
}

func TestQueryErrorFormatNoQuery(t *testing.T) {
	inner := fmt.Errorf("bad data")
	qErr := newQueryError("INSERT", "orders", "", inner)

	msg := qErr.Error()
	expected := "goqb: [INSERT] orders: bad data"
	if msg != expected {
		t.Errorf("expected %q, got %q", expected, msg)
	}
}

func TestQueryErrorUnwrapChain(t *testing.T) {
	inner := ErrEmptyData
	qErr := newQueryError("INSERT", "users", "", inner)

	if !errors.Is(qErr, ErrEmptyData) {
		t.Error("expected errors.Is to find ErrEmptyData through Unwrap")
	}
}

func TestQueryErrorAs(t *testing.T) {
	qErr := newQueryError("DELETE", "logs", "DELETE FROM logs", fmt.Errorf("timeout"))

	var target *QueryError
	if !errors.As(qErr, &target) {
		t.Fatal("expected errors.As to match QueryError")
	}
	if target.Op != "DELETE" {
		t.Errorf("expected DELETE, got %s", target.Op)
	}
	if target.Table != "logs" {
		t.Errorf("expected logs, got %s", target.Table)
	}
}

func TestBuilderInsertSentinelEmpty(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildInsert(map[string]interface{}{})
	if !errors.Is(err, ErrEmptyData) {
		t.Errorf("expected ErrEmptyData, got %v", err)
	}
}

func TestBuilderInsertSentinelUnsafe(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildInsert(map[string]interface{}{
		"name; DROP TABLE users--": "evil",
	})
	if !errors.Is(err, ErrUnsafeIdentifier) {
		t.Errorf("expected ErrUnsafeIdentifier, got %v", err)
	}
}

func TestBuilderUpdateSentinelEmpty(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildUpdate(map[string]interface{}{})
	if !errors.Is(err, ErrEmptyData) {
		t.Errorf("expected ErrEmptyData, got %v", err)
	}
}

func TestScannerInvalidDestSentinel(t *testing.T) {
	var notSlice struct{}
	err := scanRows(nil, &notSlice)
	if !errors.Is(err, ErrInvalidDest) {
		t.Errorf("expected ErrInvalidDest, got %v", err)
	}
}
