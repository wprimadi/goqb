package goqb

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// fieldMapCache caches struct type → field map to avoid repeated reflection.
var fieldMapCache sync.Map // map[reflect.Type]map[string]int

// scanRows scans all rows from *sql.Rows into a pointer to a slice of structs.
// dest must be a pointer to a slice of structs (e.g., *[]User).
// Struct fields are matched via the "db" tag.
func scanRows(rows *sql.Rows, dest interface{}) error {
	destVal := reflect.ValueOf(dest)
	if destVal.Kind() != reflect.Ptr || destVal.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("%w: must be pointer to slice, got %T", ErrInvalidDest, dest)
	}

	sliceVal := destVal.Elem()
	elemType := sliceVal.Type().Elem()

	// Handle pointer-to-struct element type
	isPtr := elemType.Kind() == reflect.Ptr
	if isPtr {
		elemType = elemType.Elem()
	}

	if elemType.Kind() != reflect.Struct {
		return fmt.Errorf("%w: slice element must be struct, got %s", ErrInvalidDest, elemType.Kind())
	}

	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("goqb: failed to get columns: %w", err)
	}

	fieldMap := buildFieldMap(elemType)

	for rows.Next() {
		elem := reflect.New(elemType).Elem()
		scanDest := make([]interface{}, len(columns))
		for i, col := range columns {
			if idx, ok := fieldMap[col]; ok {
				scanDest[i] = elem.Field(idx).Addr().Interface()
			} else {
				scanDest[i] = new(interface{})
			}
		}

		if err := rows.Scan(scanDest...); err != nil {
			return fmt.Errorf("goqb: scan error: %w", err)
		}

		if isPtr {
			ptr := reflect.New(elemType)
			ptr.Elem().Set(elem)
			sliceVal.Set(reflect.Append(sliceVal, ptr))
		} else {
			sliceVal.Set(reflect.Append(sliceVal, elem))
		}
	}

	return rows.Err()
}

// scanRow scans a single row from *sql.Rows into a pointer to a struct.
// dest must be a pointer to a struct (e.g., *User).
func scanRow(rows *sql.Rows, dest interface{}) error {
	destVal := reflect.ValueOf(dest)
	if destVal.Kind() != reflect.Ptr || destVal.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("%w: must be pointer to struct, got %T", ErrInvalidDest, dest)
	}

	elemVal := destVal.Elem()
	elemType := elemVal.Type()

	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("goqb: failed to get columns: %w", err)
	}

	fieldMap := buildFieldMap(elemType)

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return fmt.Errorf("goqb: rows error: %w", err)
		}
		return sql.ErrNoRows
	}

	scanDest := make([]interface{}, len(columns))
	for i, col := range columns {
		if idx, ok := fieldMap[col]; ok {
			scanDest[i] = elemVal.Field(idx).Addr().Interface()
		} else {
			scanDest[i] = new(interface{})
		}
	}

	if err := rows.Scan(scanDest...); err != nil {
		return fmt.Errorf("goqb: scan error: %w", err)
	}

	return nil
}

// buildFieldMap returns a cached mapping from db tag name to struct field index.
func buildFieldMap(t reflect.Type) map[string]int {
	if cached, ok := fieldMapCache.Load(t); ok {
		return cached.(map[string]int)
	}

	m := make(map[string]int, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("db")
		if tag == "" || tag == "-" {
			continue
		}
		// Handle tag options like `db:"name,omitempty"`
		if idx := strings.IndexByte(tag, ','); idx != -1 {
			tag = tag[:idx]
		}
		m[tag] = i
	}

	fieldMapCache.Store(t, m)
	return m
}
