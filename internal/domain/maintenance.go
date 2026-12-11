package domain

import (
	"cmp"
	"slices"
	"time"
)

type MaintenanceKind string
type MaintenanceStatus string
type ServiceLogKind string
type IssueSeverity string
type IssueStatus string

const (
	MaintenanceService  MaintenanceKind = "service"
	MaintenanceDocument MaintenanceKind = "document"

	MaintenanceOverdue MaintenanceStatus = "overdue"
	MaintenanceDueSoon MaintenanceStatus = "due_soon"
	MaintenanceOK      MaintenanceStatus = "ok"

	LogService  ServiceLogKind = "service"
	LogRepair   ServiceLogKind = "repair"
	LogDocument ServiceLogKind = "document"

	SeverityLow    IssueSeverity = "low"
	SeverityMedium IssueSeverity = "medium"
	SeverityHigh   IssueSeverity = "high"

	IssueOpen     IssueStatus = "open"
	IssueResolved IssueStatus = "resolved"
)

type MaintenanceItem struct {
	ID                 int64             `json:"id"`
	Kind               MaintenanceKind   `json:"kind"`
	Title              string            `json:"title"`
	Notes              string            `json:"notes"`
	IntervalMonths     *int64            `json:"intervalMonths"`
	IntervalKm         *int64            `json:"intervalKm"`
	LastDoneDate       *string           `json:"lastDoneDate"`
	LastDoneOdometerKm *int64            `json:"lastDoneOdometerKm"`
	DueDate            *string           `json:"dueDate"`
	DueOdometerKm      *int64            `json:"dueOdometerKm"`
	RemindDaysBefore   int64             `json:"remindDaysBefore"`
	RemindKmBefore     int64             `json:"remindKmBefore"`
	Status             MaintenanceStatus `json:"status"`
	DaysRemaining      *int64            `json:"daysRemaining"`
	KmRemaining        *int64            `json:"kmRemaining"`
	CreatedAt          string            `json:"createdAt"`
	UpdatedAt          string            `json:"updatedAt"`
}

type MaintenanceOverview struct {
	OdometerKm        int64             `json:"odometerKm"`
	OdometerUpdatedAt *string           `json:"odometerUpdatedAt"`
	UrgentCount       int               `json:"urgentCount"`
	OverdueCount      int               `json:"overdueCount"`
	Items             []MaintenanceItem `json:"items"`
}

func NewMaintenanceOverview(car Car, items []MaintenanceItem) MaintenanceOverview {
	overview := MaintenanceOverview{
		OdometerKm: car.OdometerKm, OdometerUpdatedAt: car.OdometerUpdatedAt, Items: items,
	}
	for _, item := range items {
		if item.Status != MaintenanceOK {
			overview.UrgentCount++
		}
		if item.Status == MaintenanceOverdue {
			overview.OverdueCount++
		}
	}
	return overview
}

type ServiceLog struct {
	ID                int64          `json:"id"`
	Kind              ServiceLogKind `json:"kind"`
	Title             string         `json:"title"`
	DoneDate          string         `json:"doneDate"`
	OdometerKm        *int64         `json:"odometerKm"`
	Amount            *Kopecks       `json:"amountKopecks"`
	Comment           string         `json:"comment"`
	MaintenanceItemID *int64         `json:"maintenanceItemId"`
	IssueID           *int64         `json:"issueId"`
	ExpenseID         *int64         `json:"expenseId"`
	AttachmentCount   int            `json:"attachmentCount"`
	CreatedAt         string         `json:"createdAt"`
	UpdatedAt         string         `json:"updatedAt"`
}

type CarIssue struct {
	ID                 int64         `json:"id"`
	Title              string        `json:"title"`
	Description        string        `json:"description"`
	Severity           IssueSeverity `json:"severity"`
	Status             IssueStatus   `json:"status"`
	ReportedDate       string        `json:"reportedDate"`
	ReportedOdometerKm *int64        `json:"reportedOdometerKm"`
	MaintenanceItemID  *int64        `json:"maintenanceItemId"`
	ResolvedAt         *string       `json:"resolvedAt"`
	ResolvedLogID      *int64        `json:"resolvedLogId"`
	CreatedAt          string        `json:"createdAt"`
	UpdatedAt          string        `json:"updatedAt"`
}

func AddCalendarMonths(date string, months int64) string {
	day, _ := time.Parse(time.DateOnly, date)
	first := time.Date(day.Year(), day.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(day.Day(), lastDay)-1).Format(time.DateOnly)
}

func AddCalendarDays(date string, days int64) string {
	day, _ := time.Parse(time.DateOnly, date)
	return day.AddDate(0, 0, int(days)).Format(time.DateOnly)
}

func EvaluateMaintenance(item MaintenanceItem, currentOdometerKm int64, today string) MaintenanceItem {
	item.DaysRemaining, item.KmRemaining = nil, nil
	if item.DueDate != nil {
		due, _ := time.Parse(time.DateOnly, *item.DueDate)
		now, _ := time.Parse(time.DateOnly, today)
		days := (due.Unix() - now.Unix()) / 86400
		item.DaysRemaining = &days
	}
	if item.DueOdometerKm != nil {
		km := *item.DueOdometerKm - currentOdometerKm
		item.KmRemaining = &km
	}
	switch {
	case within(item.DaysRemaining, -1) || within(item.KmRemaining, -1):
		item.Status = MaintenanceOverdue
	case within(item.DaysRemaining, item.RemindDaysBefore) || within(item.KmRemaining, item.RemindKmBefore):
		item.Status = MaintenanceDueSoon
	default:
		item.Status = MaintenanceOK
	}
	return item
}

func within(remaining *int64, limit int64) bool {
	return remaining != nil && *remaining <= limit
}

func SortMaintenance(items []MaintenanceItem) {
	slices.SortFunc(items, func(a, b MaintenanceItem) int {
		if order := cmp.Compare(urgency(a.Status), urgency(b.Status)); order != 0 {
			return order
		}
		if order := cmp.Compare(closestDeadline(a), closestDeadline(b)); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

func urgency(status MaintenanceStatus) int {
	switch status {
	case MaintenanceOverdue:
		return 0
	case MaintenanceDueSoon:
		return 1
	default:
		return 2
	}
}

func closestDeadline(item MaintenanceItem) int64 {
	const noDeadline = int64(1<<63 - 1)
	closest := noDeadline
	if item.DaysRemaining != nil {
		closest = *item.DaysRemaining
	}
	if item.KmRemaining != nil {
		closest = min(closest, *item.KmRemaining)
	}
	return closest
}
