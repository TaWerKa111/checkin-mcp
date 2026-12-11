package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/TaWerKa111/checkin-mcp/internal/domain"
)

const maintenanceColumns = `id, kind, title, notes, interval_months, interval_km, last_done_date,
	last_done_odometer_km, due_date, due_odometer_km, remind_days_before, remind_km_before,
	created_at, updated_at`

func scanMaintenance(row scanner) (domain.MaintenanceItem, error) {
	var item domain.MaintenanceItem
	err := row.Scan(&item.ID, &item.Kind, &item.Title, &item.Notes, &item.IntervalMonths, &item.IntervalKm,
		&item.LastDoneDate, &item.LastDoneOdometerKm, &item.DueDate, &item.DueOdometerKm,
		&item.RemindDaysBefore, &item.RemindKmBefore, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return item, err
}

func (s *Store) Maintenance(ctx context.Context, today string) (domain.Car, []domain.MaintenanceItem, error) {
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return domain.Car{}, nil, err
	}
	defer tx.Rollback()
	car, err := queryCar(ctx, tx)
	if err != nil {
		return domain.Car{}, nil, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+maintenanceColumns+" FROM maintenance_items")
	if err != nil {
		return domain.Car{}, nil, err
	}
	defer rows.Close()
	items := make([]domain.MaintenanceItem, 0)
	for rows.Next() {
		item, err := scanMaintenance(rows)
		if err != nil {
			return domain.Car{}, nil, err
		}
		items = append(items, domain.EvaluateMaintenance(item, car.OdometerKm, today))
	}
	if err := rows.Err(); err != nil {
		return domain.Car{}, nil, err
	}
	domain.SortMaintenance(items)
	return car, items, tx.Commit()
}
