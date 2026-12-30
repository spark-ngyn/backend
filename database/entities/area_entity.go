package entities

// LatLng is a [latitude, longitude] pair, the order used in every SPKLU payload.
type LatLng [2]float64

type Box struct {
	North float64 `json:"north"`
	South float64 `json:"south"`
	West  float64 `json:"west"`
	East  float64 `json:"east"`
}

type Place struct {
	Label string  `json:"label"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
}

// DemandCenter is a spot where EV owners live, spreading out as a Gaussian (km).
type DemandCenter struct {
	Place
	SxKm   float64 `json:"sx_km"`
	SyKm   float64 `json:"sy_km"`
	Weight float64 `json:"weight"`
}

type Locality struct {
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

type Unserved struct {
	Outline []LatLng `json:"outline"`
	LabelAt LatLng   `json:"label_at"`
}

type Province struct {
	ID             string `gorm:"type:varchar(20);primaryKey" json:"id"`
	SortOrder      int    `gorm:"not null" json:"sort_order"`
	Name           string `gorm:"type:varchar(100);not null" json:"name"`
	EvCars         int    `gorm:"not null" json:"ev_cars"`
	Units          int    `gorm:"not null" json:"units"`
	Recommendation string `gorm:"type:varchar(20);not null" json:"recommendation"`
	Score          int    `gorm:"not null" json:"score"`
	Note           string `gorm:"type:text" json:"note"`
	LabelAt        LatLng `gorm:"type:jsonb;serializer:json;not null" json:"label_at"`
}

type PriorityArea struct {
	ID             string    `gorm:"type:varchar(60);primaryKey" json:"id"`
	SortOrder      int       `gorm:"not null" json:"sort_order"`
	Name           string    `gorm:"type:varchar(100);not null" json:"name"`
	ShortName      string    `gorm:"type:varchar(50);not null" json:"short_name"`
	ProvinceID     string    `gorm:"type:varchar(20);not null;index" json:"province_id"`
	Score          int       `gorm:"not null" json:"score"`
	Recommendation string    `gorm:"type:varchar(20);not null" json:"recommendation"`
	Note           string    `gorm:"type:text" json:"note"`
	Position       LatLng    `gorm:"type:jsonb;serializer:json;not null" json:"position"`
	PillAt         LatLng    `gorm:"type:jsonb;serializer:json;not null" json:"pill_at"`
	Pilot          bool      `gorm:"not null;default:false" json:"pilot"`
	Province       *Province `json:"-"`
}

// Region is a UP3 service area with its own candidates, feeders and demand grid.
type Region struct {
	ID            string         `gorm:"type:varchar(40);primaryKey" json:"id"`
	SortOrder     int            `gorm:"not null" json:"sort_order"`
	Unit          string         `gorm:"type:varchar(100);not null;uniqueIndex" json:"unit"`
	ProvinceID    string         `gorm:"type:varchar(20);not null;index" json:"province_id"`
	Box           Box            `gorm:"type:jsonb;serializer:json;not null" json:"box"`
	Center        LatLng         `gorm:"type:jsonb;serializer:json;not null" json:"center"`
	EvTotal       int            `gorm:"not null" json:"ev_total"`
	DefaultSite   Place          `gorm:"type:jsonb;serializer:json;not null" json:"default_site"`
	DemandCenters []DemandCenter `gorm:"type:jsonb;serializer:json;not null" json:"demand_centers"`
	// EmptyZones are parts of the box nobody lives in (sea, port, industry).
	EmptyZones []Box      `gorm:"type:jsonb;serializer:json;not null" json:"empty_zones"`
	Localities []Locality `gorm:"type:jsonb;serializer:json;not null" json:"localities"`
	Unserved   Unserved   `gorm:"type:jsonb;serializer:json;not null" json:"unserved"`
	Province   *Province  `json:"-"`
}

type Poi struct {
	ID       string  `gorm:"type:varchar(100);primaryKey" json:"id"`
	RegionID string  `gorm:"type:varchar(40);not null;index" json:"region_id"`
	Name     string  `gorm:"type:varchar(150);not null" json:"name"`
	Kind     string  `gorm:"type:varchar(20);not null" json:"kind"`
	Lat      float64 `gorm:"not null" json:"lat"`
	Lng      float64 `gorm:"not null" json:"lng"`
	Region   *Region `json:"-"`
}

type Road struct {
	ID       string   `gorm:"type:varchar(60);primaryKey" json:"id"`
	RegionID string   `gorm:"type:varchar(40);not null;index" json:"region_id"`
	Name     string   `gorm:"type:varchar(150);not null" json:"name"`
	SpeedKmh float64  `gorm:"not null" json:"speed_kmh"`
	Path     []LatLng `gorm:"type:jsonb;serializer:json;not null" json:"path"`
	// Gates are the only entry points of a toll road; empty for ordinary roads.
	Gates  []LatLng `gorm:"type:jsonb;serializer:json;not null" json:"gates"`
	Region *Region  `json:"-"`
}
