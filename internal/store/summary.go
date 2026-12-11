package store

import (
	"context"
	"fmt"
	"math/big"
	"sort"

	"github.com/TaWerKa111/checkin-mcp/internal/domain"
)

func (s *Store) Summary(ctx context.Context, month string) (domain.Summary, error) {
	summary := domain.Summary{
		Month:           month,
		TotalKopecks:    new(big.Int),
		ByCategory:      make([]domain.CategorySummary, 0),
		AvailableMonths: make([]string, 0),
	}
	// Read the selected month's entries and available months from one SQLite snapshot.
	rows, err := s.DB.QueryContext(ctx, `
		SELECT '', category, amount_kopecks, liters_ml
		FROM expenses WHERE entry_date BETWEEN ? AND ?
		UNION ALL
		SELECT DISTINCT substr(entry_date, 1, 7), '', 0, NULL FROM expenses
		ORDER BY 1 DESC`, month+"-01", month+"-31")
	if err != nil {
		return domain.Summary{}, err
	}
	defer rows.Close()

	categories := make(map[domain.Category]*domain.CategorySummary)
	var totalML big.Int
	for rows.Next() {
		var availableMonth string
		var category domain.Category
		var amount domain.Kopecks
		var ml *int64
		if err = rows.Scan(&availableMonth, &category, &amount, &ml); err != nil {
			return domain.Summary{}, fmt.Errorf("scan summary: %w", err)
		}
		if availableMonth != "" {
			summary.AvailableMonths = append(summary.AvailableMonths, availableMonth)
			continue
		}

		bucket := categories[category]
		if bucket == nil {
			bucket = &domain.CategorySummary{Category: category, TotalKopecks: new(big.Int)}
			categories[category] = bucket
		}
		kopecks := big.NewInt(int64(amount))
		bucket.TotalKopecks.Add(bucket.TotalKopecks, kopecks)
		bucket.Count++
		summary.TotalKopecks.Add(summary.TotalKopecks, kopecks)
		summary.EntryCount++
		if category == domain.Fuel {
			summary.FuelCount++
			if ml != nil {
				totalML.Add(&totalML, big.NewInt(*ml))
			}
		}
	}
	if err = rows.Err(); err != nil {
		return domain.Summary{}, err
	}
	summary.TotalLiters, _ = new(big.Rat).SetFrac(&totalML, big.NewInt(1000)).Float64()
	for _, bucket := range categories {
		bucket.SharePercent = domain.SharePercent(bucket.TotalKopecks, summary.TotalKopecks)
		summary.ByCategory = append(summary.ByCategory, *bucket)
	}
	sort.Slice(summary.ByCategory, func(i, j int) bool {
		a, b := summary.ByCategory[i], summary.ByCategory[j]
		if cmp := a.TotalKopecks.Cmp(b.TotalKopecks); cmp != 0 {
			return cmp > 0
		}
		return a.Category < b.Category
	})
	return summary, nil
}
