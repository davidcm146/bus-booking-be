package jsonb

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSON stores a value of type T in a jsonb column. Use it as the model field
// type for any jsonb column, e.g. `Name jsonb.JSON[model.LocalizedText]`.
type JSON[T any] struct {
	Data T
}

// New wraps data for a jsonb column.
func New[T any](data T) JSON[T] {
	return JSON[T]{Data: data}
}

// Scan implements sql.Scanner. SQL NULL resets Data to its zero value.
func (j *JSON[T]) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		var zero T
		j.Data = zero
		return nil
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("jsonb: cannot scan %T into %T", src, j.Data)
	}

	var data T
	if err := json.Unmarshal(raw, &data); err != nil {
		return fmt.Errorf("jsonb: %w", err)
	}
	j.Data = data
	return nil
}

// Value implements driver.Valuer. Data that encodes to JSON null (nil map,
// slice or pointer) is written as SQL NULL so column defaults/NOT NULL apply.
func (j JSON[T]) Value() (driver.Value, error) {
	b, err := json.Marshal(j.Data)
	if err != nil {
		return nil, fmt.Errorf("jsonb: %w", err)
	}
	if string(b) == "null" {
		return nil, nil
	}
	return string(b), nil
}

// GormDataType tells GORM the column type.
func (JSON[T]) GormDataType() string {
	return "jsonb"
}

// MarshalJSON encodes JSON[T] exactly like T.
func (j JSON[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(j.Data)
}

// UnmarshalJSON decodes JSON[T] exactly like T.
func (j *JSON[T]) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &j.Data)
}
