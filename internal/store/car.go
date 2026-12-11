package store

import (
	"context"

	"github.com/TaWerKa111/checkin-mcp/internal/domain"
)

func (s *Store) Car(ctx context.Context) (domain.Car, error) {
	return queryCar(ctx, s.DB)
}

func queryCar(ctx context.Context, db rowQuerier) (domain.Car, error) {
	var car domain.Car
	var amount *domain.Kopecks
	var priceML, latestML, latestKm, previousKm *int64
	err := db.QueryRowContext(ctx, `
		WITH priced AS (
		    SELECT amount_kopecks, liters_ml FROM expenses
		    WHERE category = 'fuel' AND liters_ml IS NOT NULL
		    ORDER BY entry_date DESC, id DESC LIMIT 1
		), measured AS (
		    SELECT odometer_km, liters_ml FROM expenses
		    WHERE category = 'fuel' AND liters_ml IS NOT NULL AND odometer_km IS NOT NULL
		    ORDER BY entry_date DESC, id DESC LIMIT 2
		)
		SELECT name, spec, odometer_km, odometer_updated_at,
		       (SELECT amount_kopecks FROM priced), (SELECT liters_ml FROM priced),
		       (SELECT liters_ml FROM measured LIMIT 1), (SELECT odometer_km FROM measured LIMIT 1),
		       (SELECT odometer_km FROM measured LIMIT 1 OFFSET 1)
		FROM cars WHERE id = 1`).Scan(
		&car.Name, &car.Spec, &car.OdometerKm, &car.OdometerUpdatedAt,
		&amount, &priceML, &latestML, &latestKm, &previousKm)
	if err != nil {
		return domain.Car{}, err
	}
	car.FuelStats.AvgLitersPer100Km = domain.Consumption(latestKm, previousKm, latestML)
	car.FuelStats.LastPricePerLiterKopecks = domain.PricePerLiter(amount, priceML)
	return car, nil
}
