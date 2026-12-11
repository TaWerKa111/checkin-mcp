package domain

import (
	"fmt"
	"math/big"
)

type SearchScope string

const (
	SearchAll         SearchScope = "all"
	SearchExpenses    SearchScope = "expenses"
	SearchServiceLogs SearchScope = "service_logs"
)

type SearchFilter struct {
	Query    string
	Category *Category
	From     string
	To       string
	Scope    SearchScope
	Limit    int
}

type SearchResult struct {
	Query               string       `json:"query"`
	Expenses            []Expense    `json:"expenses"`
	ServiceLogs         []ServiceLog `json:"serviceLogs"`
	TotalExpenseKopecks *big.Int     `json:"totalExpenseKopecks"`
}

func CategoryLabelRU(c Category) string {
	switch c {
	case Fuel:
		return "Топливо"
	case Service:
		return "Сервис"
	case Wash:
		return "Мойка"
	case Parking:
		return "Парковка"
	case Insurance:
		return "Страховка"
	case Other:
		return "Другое"
	default:
		return string(c)
	}
}

func ServiceLogKindLabelRU(k ServiceLogKind) string {
	switch k {
	case LogService:
		return "ТО"
	case LogRepair:
		return "Ремонт"
	case LogDocument:
		return "Документы"
	default:
		return string(k)
	}
}

// ParseRublesToKopecks parses a decimal ruble amount strictly into integer kopecks without floats.

func FormatRublesCSV(k Kopecks) string {
	val := int64(k)
	sign := ""
	if val < 0 {
		sign = "-"
		val = -val
	}
	return fmt.Sprintf("%s%d.%02d", sign, val/100, val%100)
}
