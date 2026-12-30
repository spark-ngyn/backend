package entities

type Substation struct {
	ID       string  `gorm:"type:varchar(60);primaryKey" json:"id"`
	RegionID string  `gorm:"type:varchar(40);not null;index" json:"region_id"`
	Name     string  `gorm:"type:varchar(100);not null" json:"name"`
	Lat      float64 `gorm:"not null" json:"lat"`
	Lng      float64 `gorm:"not null" json:"lng"`
	Region   *Region `json:"-"`
}

type Feeder struct {
	ID           string   `gorm:"type:varchar(60);primaryKey" json:"id"`
	RegionID     string   `gorm:"type:varchar(40);not null;index" json:"region_id"`
	SubstationID string   `gorm:"type:varchar(60);not null;index" json:"substation_id"`
	Name         string   `gorm:"type:varchar(100);not null" json:"name"`
	LoadPct      float64  `gorm:"not null" json:"load_pct"`
	CapacityMw   float64  `gorm:"not null" json:"capacity_mw"`
	Route        []LatLng `gorm:"type:jsonb;serializer:json;not null" json:"route"`
	// HourlyLoadMw holds 24 values, 00.00 to 23.00.
	HourlyLoadMw []float64   `gorm:"type:jsonb;serializer:json;not null" json:"hourly_load_mw"`
	Region       *Region     `json:"-"`
	Substation   *Substation `json:"-"`
}
