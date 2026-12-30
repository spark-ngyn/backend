package entities

import "time"

// MonthlyMetric is one month of Java-wide figures. A null column was not published that month.
type MonthlyMetric struct {
	Month         string   `gorm:"type:varchar(7);primaryKey" json:"month"`
	EnergyMwh     *float64 `json:"energy_mwh"`
	PriceRpPerKwh *float64 `json:"price_rp_per_kwh"`
	UtilPct       *float64 `json:"util_pct"`
	Units         *int     `json:"units"`
	Locations     *int     `json:"locations"`
	EvCars        *int     `json:"ev_cars"`
	EvGrowthPct   *float64 `json:"ev_growth_pct"`
}

// DataSnapshot records which date the loaded data describes; the latest row is current.
type DataSnapshot struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AsOf          time.Time `gorm:"type:timestamp with time zone;not null" json:"as_of"`
	UtilTargetPct float64   `gorm:"not null" json:"util_target_pct"`
}
