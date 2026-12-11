package store

import (
	"context"
	"math/big"
	"strconv"
	"strings"

	"github.com/TaWerKa111/checkin-mcp/internal/domain"
)

func (s *Store) Search(ctx context.Context, filter domain.SearchFilter) (domain.SearchResult, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	scope := filter.Scope
	if scope == "" {
		scope = domain.SearchAll
	}
	needle := strings.ToLower(strings.TrimSpace(filter.Query))

	result := domain.SearchResult{
		Query:               strings.TrimSpace(filter.Query),
		Expenses:            make([]domain.Expense, 0),
		ServiceLogs:         make([]domain.ServiceLog, 0),
		TotalExpenseKopecks: new(big.Int),
	}

	if scope == domain.SearchAll || scope == domain.SearchExpenses {
		expenses, err := s.searchExpenses(ctx, needle, filter.Category, filter.From, filter.To, limit)
		if err != nil {
			return result, err
		}
		result.Expenses = expenses
		for _, e := range expenses {
			result.TotalExpenseKopecks.Add(result.TotalExpenseKopecks, big.NewInt(int64(e.Amount)))
		}
	}

	if (scope == domain.SearchAll || scope == domain.SearchServiceLogs) && filter.Category == nil {
		logs, err := s.searchServiceLogs(ctx, needle, filter.From, filter.To, limit)
		if err != nil {
			return result, err
		}
		result.ServiceLogs = logs
	}

	return result, nil
}

func (s *Store) searchExpenses(ctx context.Context, needle string, category *domain.Category, from, to string, limit int) ([]domain.Expense, error) {
	var where []string
	var args []any
	if category != nil {
		where = append(where, "e.category = ?")
		args = append(args, *category)
	}
	if from != "" {
		where = append(where, "e.entry_date >= ?")
		args = append(args, from)
	}
	if to != "" {
		where = append(where, "e.entry_date <= ?")
		args = append(args, to)
	}

	query := "SELECT " + expenseSelectColumns + " FROM expenses e"
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY e.entry_date DESC, e.id DESC"

	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Expense, 0)
	for rows.Next() {
		e, err := scanExpenseWithCount(rows)
		if err != nil {
			return nil, err
		}
		if needle != "" && !expenseMatchesQuery(e, needle) {
			continue
		}
		items = append(items, e)
		if len(items) >= limit {
			break
		}
	}
	return items, rows.Err()
}

func expenseMatchesQuery(e domain.Expense, needle string) bool {
	if strings.Contains(strings.ToLower(e.Comment), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(domain.CategoryLabelRU(e.Category)), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(string(e.Category)), needle) {
		return true
	}
	if strings.Contains(e.Date, needle) {
		return true
	}
	if strings.Contains(domain.FormatRublesCSV(e.Amount), needle) || strings.Contains(strconv.FormatInt(int64(e.Amount)/100, 10), needle) {
		return true
	}
	if e.OdometerKm != nil && strings.Contains(strconv.FormatInt(*e.OdometerKm, 10), needle) {
		return true
	}
	return false
}

func (s *Store) searchServiceLogs(ctx context.Context, needle, from, to string, limit int) ([]domain.ServiceLog, error) {
	var where []string
	var args []any
	if from != "" {
		where = append(where, "sl.done_date >= ?")
		args = append(args, from)
	}
	if to != "" {
		where = append(where, "sl.done_date <= ?")
		args = append(args, to)
	}

	query := "SELECT " + logSelectColumns + " FROM service_logs sl"
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY sl.done_date DESC, sl.id DESC"

	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.ServiceLog, 0)
	for rows.Next() {
		l, err := scanServiceLogWithCount(rows)
		if err != nil {
			return nil, err
		}
		if needle != "" && !serviceLogMatchesQuery(l, needle) {
			continue
		}
		items = append(items, l)
		if len(items) >= limit {
			break
		}
	}
	return items, rows.Err()
}

func serviceLogMatchesQuery(l domain.ServiceLog, needle string) bool {
	if strings.Contains(strings.ToLower(l.Title), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(l.Comment), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(domain.ServiceLogKindLabelRU(l.Kind)), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(string(l.Kind)), needle) {
		return true
	}
	if strings.Contains(l.DoneDate, needle) {
		return true
	}
	if l.Amount != nil && (strings.Contains(domain.FormatRublesCSV(*l.Amount), needle) || strings.Contains(strconv.FormatInt(int64(*l.Amount)/100, 10), needle)) {
		return true
	}
	if l.OdometerKm != nil && strings.Contains(strconv.FormatInt(*l.OdometerKm, 10), needle) {
		return true
	}
	return false
}
