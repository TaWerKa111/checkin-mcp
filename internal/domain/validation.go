package domain

import "time"

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func (c Category) Valid() bool {
	switch c {
	case Fuel, Service, Wash, Parking, Insurance, Other:
		return true
	}
	return false
}

func ValidateDate(field, value string) error {
	if len(value) == len(time.DateOnly) {
		date, err := time.Parse(time.DateOnly, value)
		if err == nil && date.Year() > 0 && date.Format(time.DateOnly) == value {
			return nil
		}
	}
	return &ValidationError{field, "Укажите дату в формате ГГГГ-ММ-ДД."}
}

func ValidateMonth(value string) error {
	const layout = "2006-01"
	if len(value) == len(layout) {
		month, err := time.Parse(layout, value)
		if err == nil && month.Year() > 0 && month.Format(layout) == value {
			return nil
		}
	}
	return &ValidationError{"month", "Укажите месяц в формате ГГГГ-ММ."}
}

func ValidateIssueFilter(status string) error {
	switch status {
	case "", "all", string(IssueOpen), string(IssueResolved):
		return nil
	default:
		return &ValidationError{"status", "Выберите допустимый статус проблемы."}
	}
}
