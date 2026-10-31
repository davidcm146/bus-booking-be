package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type AdministrativeArea struct {
	ID        int `gorm:"primaryKey"`
	ParentID  *int
	Name      LocalizedText
	Code      *string
	Latitude  *float64
	Longitude *float64
	CreatedAt time.Time
	UpdatedAt time.Time
	Deleted   bool
	DeletedAt *time.Time
}

// Scan implements sql.Scanner for reading a localized JSONB column.
func (t *LocalizedText) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		return nil
	case []byte:
		return json.Unmarshal(v, t)
	case string:
		return json.Unmarshal([]byte(v), t)
	}
	return fmt.Errorf("unsupported type %T for LocalizedText", src)
}

// Value implements driver.Valuer for writing a localized JSONB column.
func (t LocalizedText) Value() (driver.Value, error) {
	b, err := json.Marshal(t)
	return string(b), err
}
