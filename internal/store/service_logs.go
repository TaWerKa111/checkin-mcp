package store

import (
	"github.com/TaWerKa111/checkin-mcp/internal/domain"
)

const logSelectColumns = `sl.id, sl.kind, sl.title, sl.done_date, sl.odometer_km, sl.amount_kopecks, sl.comment,
	sl.maintenance_item_id, sl.issue_id, sl.expense_id,
	(SELECT COUNT(*) FROM attachments a WHERE a.service_log_id = sl.id), sl.created_at, sl.updated_at`

func scanServiceLogWithCount(row scanner) (domain.ServiceLog, error) {
	var log domain.ServiceLog
	err := row.Scan(&log.ID, &log.Kind, &log.Title, &log.DoneDate, &log.OdometerKm, &log.Amount,
		&log.Comment, &log.MaintenanceItemID, &log.IssueID, &log.ExpenseID, &log.AttachmentCount, &log.CreatedAt, &log.UpdatedAt)
	return log, err
}
