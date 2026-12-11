package domain

import (
	"math"
	"math/big"
)

func Consumption(latestKm, previousKm, latestML *int64) *float64 {
	if latestKm == nil || previousKm == nil || latestML == nil || *latestKm <= *previousKm {
		return nil
	}
	// Milliliters divided by kilometers and by ten gives liters per 100 km.
	avg := math.Round(float64(*latestML)/float64(*latestKm-*previousKm)) / 10
	return &avg
}

func PricePerLiter(amount *Kopecks, ml *int64) *big.Int {
	if amount == nil || ml == nil {
		return nil
	}
	return roundedRatio(big.NewInt(int64(*amount)), 1000, big.NewInt(*ml))
}

func SharePercent(amount, total *big.Int) int64 {
	return roundedRatio(amount, 100, total).Int64()
}

func roundedRatio(value *big.Int, multiplier int64, denominator *big.Int) *big.Int {
	// Intermediate multiplication and monthly totals can exceed int64 even if each expense fits.
	numerator := new(big.Int).Mul(value, big.NewInt(multiplier))
	half := new(big.Int).Rsh(denominator, 1)
	return numerator.Add(numerator, half).Quo(numerator, denominator)
}
