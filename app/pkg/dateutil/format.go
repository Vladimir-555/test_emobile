package dateutil

import (
	"fmt"
	"time"
)

// ParseMonthYear принимает строку в формате "MM-YYYY"
// и возвращает time.Time, нормализованный до первого дня месяца.
func ParseMonthYear(input string) (time.Time, error) {
	parsed, err := time.Parse("01-2006", input)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid MM-YYYY format: %w", err)
	}
	return time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}
