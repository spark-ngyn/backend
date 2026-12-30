package entities

import "github.com/google/uuid"

type MarketWeights struct {
	Demand float64 `json:"demand" binding:"gte=0,lte=100"`
	Gap    float64 `json:"gap" binding:"gte=0,lte=100"`
	Access float64 `json:"access" binding:"gte=0,lte=100"`
	Queue  float64 `json:"queue" binding:"gte=0,lte=100"`
}

type InvestWeights struct {
	Economics float64 `json:"economics" binding:"gte=0,lte=100"`
	Grid      float64 `json:"grid" binding:"gte=0,lte=100"`
	Land      float64 `json:"land" binding:"gte=0,lte=100"`
	Partner   float64 `json:"partner" binding:"gte=0,lte=100"`
}

// ScoreWeight holds one user's scoring weights; no row means the default weights.
type ScoreWeight struct {
	UserID uuid.UUID     `gorm:"type:uuid;primaryKey" json:"-"`
	Market MarketWeights `gorm:"type:jsonb;serializer:json;not null" json:"market"`
	Invest InvestWeights `gorm:"type:jsonb;serializer:json;not null" json:"invest"`
	User   *User         `gorm:"constraint:OnDelete:CASCADE" json:"-"`

	Timestamp
}

// SimulationScenario is a scenario a user saved in the location simulator.
type SimulationScenario struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID        uuid.UUID `gorm:"type:uuid;not null;index" json:"-"`
	RegionID      string    `gorm:"type:varchar(40);not null;index" json:"region_id"`
	Name          string    `gorm:"type:varchar(100);not null" json:"name"`
	StationType   string    `gorm:"type:varchar(20);not null" json:"station_type"`
	Lat           float64   `gorm:"not null" json:"lat"`
	Lng           float64   `gorm:"not null" json:"lng"`
	Dc            int       `gorm:"not null" json:"dc"`
	Ac            int       `gorm:"not null" json:"ac"`
	MarginRp      int       `gorm:"not null" json:"margin_rp"`
	InvestBillion *float64  `json:"invest_billion"`
	Score         int       `gorm:"not null" json:"score"`
	PaybackYears  *float64  `json:"payback_years"`
	Place         string    `gorm:"type:varchar(200);not null" json:"place"`
	User          *User     `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	Region        *Region   `json:"-"`

	Timestamp
}
