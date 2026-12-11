package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/TaWerKa111/checkin-mcp/internal/domain"
)

const issueColumns = `id, title, description, severity, status, reported_date, reported_odometer_km,
	maintenance_item_id, resolved_at, resolved_log_id, created_at, updated_at`

func scanIssue(row scanner) (domain.CarIssue, error) {
	var issue domain.CarIssue
	err := row.Scan(&issue.ID, &issue.Title, &issue.Description, &issue.Severity, &issue.Status,
		&issue.ReportedDate, &issue.ReportedOdometerKm, &issue.MaintenanceItemID, &issue.ResolvedAt,
		&issue.ResolvedLogID, &issue.CreatedAt, &issue.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return issue, err
}

func (s *Store) Issues(ctx context.Context, status string) ([]domain.CarIssue, error) {
	if err := domain.ValidateIssueFilter(status); err != nil {
		return nil, err
	}
	query := "SELECT " + issueColumns + " FROM car_issues"
	var args []any
	if status != "" && status != "all" {
		query += " WHERE status = ?"
		args = append(args, status)
	}
	query += " ORDER BY status ASC, reported_date DESC, id DESC"
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	issues := make([]domain.CarIssue, 0)
	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		issues = append(issues, issue)
	}
	return issues, rows.Err()
}
