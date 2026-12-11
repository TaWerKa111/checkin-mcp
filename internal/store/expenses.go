package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/TaWerKa111/checkin-mcp/internal/domain"
)

const expenseSelectColumns = `e.id, e.entry_date, e.category, e.amount_kopecks, e.liters_ml, e.odometer_km, e.comment, e.source,
	(SELECT COUNT(*) FROM attachments a WHERE a.expense_id = e.id), e.created_at, e.updated_at`

type scanner interface {
	Scan(dest ...any) error
}

type rowQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func scanExpenseWithCount(row scanner) (domain.Expense, error) {
	var e domain.Expense
	err := row.Scan(&e.ID, &e.Date, &e.Category, &e.Amount, &e.LitersML, &e.OdometerKm,
		&e.Comment, &e.Source, &e.AttachmentCount, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return e, err
}
