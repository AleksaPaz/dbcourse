package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Date представляет дату в формате ГГГГ-ММ-ДД без времени.
type Date time.Time

const dateLayout = "2006-01-02"

// Time возвращает значение Date в виде time.Time.
func (d Date) Time() time.Time {
	return time.Time(d)
}

// MarshalJSON преобразует дату в строку формата ГГГГ-ММ-ДД.
func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Time().Format(dateLayout))
}

// UnmarshalJSON разбирает дату из строки формата ГГГГ-ММ-ДД.
func (d *Date) UnmarshalJSON(value []byte) error {
	var dateString string
	if err := json.Unmarshal(value, &dateString); err != nil {
		return fmt.Errorf("date must be a string in YYYY-MM-DD format: %w", err)
	}

	parsed, err := time.Parse(dateLayout, dateString)
	if err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}

	*d = Date(parsed)
	return nil
}

// Scan преобразует значение даты из PostgreSQL в Date.
func (d *Date) Scan(value any) error {
	switch value := value.(type) {
	case time.Time:
		*d = Date(value)
		return nil
	case nil:
		return fmt.Errorf("cannot scan NULL into Date")
	default:
		return fmt.Errorf("unsupported date type: %T", value)
	}
}

// Value преобразует Date в значение, которое понимает драйвер PostgreSQL.
func (d Date) Value() (driver.Value, error) {
	return d.Time(), nil
}

// String возвращает дату в формате ГГГГ-ММ-ДД.
func (d Date) String() string {
	return strings.TrimSpace(d.Time().Format(dateLayout))
}
