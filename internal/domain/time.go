package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// Time представляет дату и время с часовым поясом.
type Time time.Time

// TimeValue возвращает значение Time в виде time.Time.
func (t Time) TimeValue() time.Time {
	return time.Time(t)
}

// MarshalJSON преобразует дату и время в строку RFC3339.
func (t Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.TimeValue().Format(time.RFC3339Nano))
}

// UnmarshalJSON разбирает дату и время из строки RFC3339.
func (t *Time) UnmarshalJSON(value []byte) error {
	var parsed time.Time
	if err := json.Unmarshal(value, &parsed); err != nil {
		return fmt.Errorf("invalid datetime format: %w", err)
	}
	*t = Time(parsed)
	return nil
}

// Scan преобразует значение времени из PostgreSQL в Time.
func (t *Time) Scan(value any) error {
	switch value := value.(type) {
	case time.Time:
		*t = Time(value)
		return nil
	case nil:
		return fmt.Errorf("cannot scan NULL into Time")
	default:
		return fmt.Errorf("unsupported time type: %T", value)
	}
}

// Value преобразует Time в значение, которое понимает драйвер PostgreSQL.
func (t Time) Value() (driver.Value, error) {
	return t.TimeValue(), nil
}
