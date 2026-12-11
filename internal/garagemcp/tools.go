package garagemcp

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/TaWerKa111/checkin-mcp/internal/domain"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 100
)

type emptyInput struct{}

type carResult struct {
	Name              string           `json:"name"`
	Spec              string           `json:"spec"`
	OdometerKm        int64            `json:"odometerKm"`
	OdometerUpdatedAt *string          `json:"odometerUpdatedAt"`
	FuelStats         domain.FuelStats `json:"fuelStats"`
}

type openIssuesResult struct {
	Items []domain.CarIssue `json:"items"`
}

type expenseSummaryInput struct {
	Month string `json:"month,omitempty" jsonschema:"Optional target month in YYYY-MM format. Defaults to the current server month when omitted."`
}

type searchJournalInput struct {
	Query    string `json:"query,omitempty" jsonschema:"Optional case-insensitive text substring matched against expense comments, categories, dates, amounts, odometer readings, and service log titles or comments."`
	From     string `json:"from,omitempty" jsonschema:"Optional inclusive start date in YYYY-MM-DD format."`
	To       string `json:"to,omitempty" jsonschema:"Optional inclusive end date in YYYY-MM-DD format."`
	Scope    string `json:"scope,omitempty" jsonschema:"Optional record scope: all (default), expenses, or service_logs."`
	Category string `json:"category,omitempty" jsonschema:"Optional expense category filter: fuel, service, wash, parking, insurance, or other."`
	Limit    *int   `json:"limit,omitempty" jsonschema:"Optional maximum number of records returned per record type (1 to 100, default 20)."`
}

type journalExpense struct {
	domain.Expense
	LitersML *int64 `json:"litersMl"`
}

type searchJournalResult struct {
	Query               string              `json:"query"`
	Expenses            []journalExpense    `json:"expenses"`
	ServiceLogs         []domain.ServiceLog `json:"serviceLogs"`
	TotalExpenseKopecks *big.Int            `json:"totalExpenseKopecks"`
}

func (a *adapter) registerTools(server *mcp.Server) {
	// Handlers returning big.Int use any output because jsonschema-go infers a string for a JSON number.
	mcp.AddTool(server, readOnlyTool("get_car", "Get car profile",
		"Return the car description, current odometer and fuel statistics."), a.getCar)
	mcp.AddTool(server, readOnlyTool("get_maintenance", "Get maintenance overview",
		"Return maintenance and document deadlines, ordered by urgency based on current date and odometer."), a.getMaintenance)
	mcp.AddTool(server, readOnlyTool("list_open_issues", "List open issues",
		"Return open vehicle issues, newest first."), a.listOpenIssues)
	mcp.AddTool(server, readOnlyTool("get_expense_summary", "Get monthly expense summary",
		"Return expense and fuel totals and a category breakdown for the requested month."), a.getExpenseSummary)
	mcp.AddTool(server, readOnlyTool("search_journal", "Search garage journal",
		"Search expenses and service or repair logs. Fuel volume is in milliliters (litersMl). totalExpenseKopecks sums the returned expenses."), a.searchJournal)
}

func (a *adapter) getCar(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
	car, err := a.store.Car(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load car profile: %w", err)
	}
	return nil, carResult{
		Name:              car.Name,
		Spec:              car.Spec,
		OdometerKm:        car.OdometerKm,
		OdometerUpdatedAt: car.OdometerUpdatedAt,
		FuelStats:         car.FuelStats,
	}, nil
}

func (a *adapter) getMaintenance(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, domain.MaintenanceOverview, error) {
	car, items, err := a.store.Maintenance(ctx, domain.Today())
	if err != nil {
		return nil, domain.MaintenanceOverview{}, fmt.Errorf("load maintenance overview: %w", err)
	}
	return nil, domain.NewMaintenanceOverview(car, items), nil
}

func (a *adapter) listOpenIssues(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, openIssuesResult, error) {
	items, err := a.store.Issues(ctx, string(domain.IssueOpen))
	if err != nil {
		return nil, openIssuesResult{}, fmt.Errorf("list open issues: %w", err)
	}
	return nil, openIssuesResult{Items: items}, nil
}

func (a *adapter) getExpenseSummary(ctx context.Context, _ *mcp.CallToolRequest, in expenseSummaryInput) (*mcp.CallToolResult, any, error) {
	month := strings.TrimSpace(in.Month)
	if month == "" {
		month = domain.CurrentMonth()
	} else if err := domain.ValidateMonth(month); err != nil {
		return nil, nil, err
	}

	summary, err := a.store.Summary(ctx, month)
	if err != nil {
		return nil, nil, fmt.Errorf("load expense summary: %w", err)
	}
	return nil, summary, nil
}

func (a *adapter) searchJournal(ctx context.Context, _ *mcp.CallToolRequest, in searchJournalInput) (*mcp.CallToolResult, any, error) {
	filter := domain.SearchFilter{
		Query: in.Query,
		From:  strings.TrimSpace(in.From),
		To:    strings.TrimSpace(in.To),
		Scope: domain.SearchScope(strings.TrimSpace(in.Scope)),
		Limit: defaultSearchLimit,
	}

	if filter.Scope == "" {
		filter.Scope = domain.SearchAll
	}
	switch filter.Scope {
	case domain.SearchAll, domain.SearchExpenses, domain.SearchServiceLogs:
	default:
		return nil, nil, &domain.ValidationError{Field: "scope", Message: "must be one of: all, expenses, service_logs"}
	}

	if catRaw := strings.TrimSpace(in.Category); catRaw != "" {
		cat := domain.Category(catRaw)
		if !cat.Valid() {
			return nil, nil, &domain.ValidationError{Field: "category", Message: "must be one of: fuel, service, wash, parking, insurance, other"}
		}
		filter.Category = &cat
	}

	if filter.From != "" {
		if err := domain.ValidateDate("from", filter.From); err != nil {
			return nil, nil, err
		}
	}
	if filter.To != "" {
		if err := domain.ValidateDate("to", filter.To); err != nil {
			return nil, nil, err
		}
	}
	if filter.From != "" && filter.To != "" && filter.To < filter.From {
		return nil, nil, &domain.ValidationError{Field: "to", Message: "end date cannot be earlier than start date (from)"}
	}

	if in.Limit != nil {
		if *in.Limit < 1 || *in.Limit > maxSearchLimit {
			return nil, nil, &domain.ValidationError{Field: "limit", Message: fmt.Sprintf("must be between 1 and %d", maxSearchLimit)}
		}
		filter.Limit = *in.Limit
	}

	result, err := a.store.Search(ctx, filter)
	if err != nil {
		return nil, nil, fmt.Errorf("search journal: %w", err)
	}

	expenses := make([]journalExpense, 0, len(result.Expenses))
	for _, e := range result.Expenses {
		expenses = append(expenses, journalExpense{
			Expense:  e,
			LitersML: e.LitersML,
		})
	}
	return nil, searchJournalResult{
		Query:               result.Query,
		Expenses:            expenses,
		ServiceLogs:         result.ServiceLogs,
		TotalExpenseKopecks: result.TotalExpenseKopecks,
	}, nil
}

func readOnlyTool(name, title, description string) *mcp.Tool {
	openWorld := false
	return &mcp.Tool{
		Name: name, Title: title, Description: description,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}
}
