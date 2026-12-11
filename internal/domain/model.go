package domain

import (
	"math/big"
	"time"
)

type Kopecks int64

type Category string

const (
	Fuel      Category = "fuel"
	Service   Category = "service"
	Wash      Category = "wash"
	Parking   Category = "parking"
	Insurance Category = "insurance"
	Other     Category = "other"
)

type EntrySource string

const (
	Manual EntrySource = "manual"
	QR     EntrySource = "qr"
	Photo  EntrySource = "photo"
	Voice  EntrySource = "voice"
)

type Expense struct {
	ID              int64       `json:"id"`
	Date            string      `json:"date"`
	Category        Category    `json:"category"`
	Amount          Kopecks     `json:"amountKopecks"`
	LitersML        *int64      `json:"-"`
	OdometerKm      *int64      `json:"odometerKm"`
	Comment         string      `json:"comment"`
	Source          EntrySource `json:"source"`
	AttachmentCount int         `json:"attachmentCount"`
	CreatedAt       string      `json:"createdAt"`
	UpdatedAt       string      `json:"updatedAt"`
}

type Car struct {
	Name              string
	Spec              string
	OdometerKm        int64
	OdometerUpdatedAt *string
	FuelStats         FuelStats
}

type FuelStats struct {
	AvgLitersPer100Km        *float64 `json:"avgLitersPer100Km"`
	LastPricePerLiterKopecks *big.Int `json:"lastPricePerLiterKopecks"`
}

type CategorySummary struct {
	Category     Category `json:"category"`
	TotalKopecks *big.Int `json:"totalKopecks"`
	Count        int64    `json:"count"`
	SharePercent int64    `json:"sharePercent"`
}

type Summary struct {
	Month           string            `json:"month"`
	TotalKopecks    *big.Int          `json:"totalKopecks"`
	EntryCount      int64             `json:"entryCount"`
	FuelCount       int64             `json:"fuelCount"`
	TotalLiters     float64           `json:"totalLiters"`
	ByCategory      []CategorySummary `json:"byCategory"`
	AvailableMonths []string          `json:"availableMonths"`
}

func Today() string {
	return time.Now().Format(time.DateOnly)
}

func CurrentMonth() string {
	return time.Now().Format("2006-01")
}
