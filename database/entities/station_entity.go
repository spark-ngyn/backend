package entities

// MarketIndicators and InvestIndicators are scored 1 to 5.
type MarketIndicators struct {
	Demand float64 `json:"demand"`
	Gap    float64 `json:"gap"`
	Access float64 `json:"access"`
	Queue  float64 `json:"queue"`
}

type InvestIndicators struct {
	Economics float64 `json:"economics"`
	Grid      float64 `json:"grid"`
	Land      float64 `json:"land"`
	Partner   float64 `json:"partner"`
}

type StationPlan struct {
	Dc         int `json:"dc"`
	Ac         int `json:"ac"`
	MotorBoxes int `json:"motor_boxes"`
	LandM2     int `json:"land_m2"`
}

// Candidate is a proposed SPKLU site, or an existing one under review.
type Candidate struct {
	ID            string           `gorm:"type:varchar(100);primaryKey" json:"id"`
	RegionID      string           `gorm:"type:varchar(40);not null;index" json:"region_id"`
	FeederID      string           `gorm:"type:varchar(60);not null;index" json:"feeder_id"`
	Name          string           `gorm:"type:varchar(150);not null" json:"name"`
	District      string           `gorm:"type:varchar(100);not null" json:"district"`
	Note          string           `gorm:"type:text" json:"note"`
	Address       string           `gorm:"type:text" json:"address"`
	Lat           float64          `gorm:"not null" json:"lat"`
	Lng           float64          `gorm:"not null" json:"lng"`
	Existing      bool             `gorm:"not null;default:false" json:"existing"`
	Market        MarketIndicators `gorm:"type:jsonb;serializer:json;not null" json:"market"`
	Invest        InvestIndicators `gorm:"type:jsonb;serializer:json;not null" json:"invest"`
	Grid          string           `gorm:"type:varchar(20);not null" json:"grid"`
	EvWithin10Min int              `gorm:"column:ev_within_10_min;not null" json:"ev_within_10_min"`
	CapexBillion  float64          `gorm:"not null" json:"capex_billion"`
	PaybackYears  float64          `gorm:"not null" json:"payback_years"`
	Plan          StationPlan      `gorm:"type:jsonb;serializer:json;not null" json:"plan"`
	Highlight     string           `gorm:"type:text" json:"highlight"`
	Region        *Region          `json:"-"`
	Feeder        *Feeder          `json:"-"`
}

// Station is an operating SPKLU. Usage columns are model estimates, not metered data.
type Station struct {
	ID             string    `gorm:"type:varchar(100);primaryKey" json:"id"`
	Name           string    `gorm:"type:varchar(200);not null" json:"name"`
	City           string    `gorm:"type:varchar(100);not null" json:"city"`
	ProvinceID     string    `gorm:"type:varchar(20);not null;index" json:"province_id"`
	Lat            float64   `gorm:"not null" json:"lat"`
	Lng            float64   `gorm:"not null" json:"lng"`
	MaxKw          float64   `gorm:"not null" json:"max_kw"`
	Machines       int       `gorm:"not null" json:"machines"`
	Approx         bool      `gorm:"not null;default:false" json:"approx"`
	Source         string    `gorm:"type:varchar(20);not null" json:"source"`
	UtilPct        float64   `gorm:"not null" json:"util_pct"`
	QueuePct       float64   `gorm:"not null" json:"queue_pct"`
	KwhPerMonth    float64   `gorm:"not null" json:"kwh_per_month"`
	SessionsPerDay float64   `gorm:"not null" json:"sessions_per_day"`
	Province       *Province `json:"-"`
}
