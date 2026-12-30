package dto

import (
	"errors"

	"github.com/spark-ngyn/backend/database/entities"
)

const (
	MESSAGE_FAILED_GET_DATA_FROM_BODY = "failed get data from body"
	MESSAGE_FAILED_GET_DATASET        = "failed get dataset"
	MESSAGE_FAILED_GET_WEIGHTS        = "failed get weights"
	MESSAGE_FAILED_SAVE_WEIGHTS       = "failed save weights"
	MESSAGE_FAILED_RESET_WEIGHTS      = "failed reset weights"
	MESSAGE_FAILED_GET_SCENARIOS      = "failed get scenarios"
	MESSAGE_FAILED_CREATE_SCENARIO    = "failed create scenario"
	MESSAGE_FAILED_DELETE_SCENARIO    = "failed delete scenario"

	MESSAGE_SUCCESS_GET_DATASET     = "success get dataset"
	MESSAGE_SUCCESS_GET_WEIGHTS     = "success get weights"
	MESSAGE_SUCCESS_SAVE_WEIGHTS    = "success save weights"
	MESSAGE_SUCCESS_RESET_WEIGHTS   = "success reset weights"
	MESSAGE_SUCCESS_GET_SCENARIOS   = "success get scenarios"
	MESSAGE_SUCCESS_CREATE_SCENARIO = "success create scenario"
	MESSAGE_SUCCESS_DELETE_SCENARIO = "success delete scenario"
)

var (
	ErrDatasetEmpty     = errors.New("planning data has not been seeded")
	ErrRegionNotFound   = errors.New("region not found")
	ErrScenarioNotFound = errors.New("scenario not found")
)

type (
	// DatasetResponse is everything the planning screens draw and calculate from.
	DatasetResponse struct {
		Snapshot       entities.DataSnapshot    `json:"snapshot"`
		MonthlyMetrics []entities.MonthlyMetric `json:"monthly_metrics"`
		Provinces      []entities.Province      `json:"provinces"`
		PriorityAreas  []entities.PriorityArea  `json:"priority_areas"`
		Regions        []entities.Region        `json:"regions"`
		Pois           []entities.Poi           `json:"pois"`
		Roads          []entities.Road          `json:"roads"`
		Substations    []entities.Substation    `json:"substations"`
		Feeders        []entities.Feeder        `json:"feeders"`
		Candidates     []entities.Candidate     `json:"candidates"`
		Stations       []entities.Station       `json:"stations"`
	}

	WeightsRequest struct {
		Market *entities.MarketWeights `json:"market" binding:"required"`
		Invest *entities.InvestWeights `json:"invest" binding:"required"`
	}

	// ScenarioRequest mirrors the limits of the simulator's own controls.
	ScenarioRequest struct {
		RegionID      string   `json:"region_id" binding:"required,max=40"`
		Name          string   `json:"name" binding:"required,max=100"`
		StationType   string   `json:"station_type" binding:"required,oneof=center standar ac"`
		Lat           float64  `json:"lat" binding:"required,latitude"`
		Lng           float64  `json:"lng" binding:"required,longitude"`
		Dc            int      `json:"dc" binding:"gte=0,lte=8"`
		Ac            int      `json:"ac" binding:"gte=0,lte=6"`
		MarginRp      int      `json:"margin_rp" binding:"gte=500,lte=2000"`
		InvestBillion *float64 `json:"invest_billion" binding:"omitempty,gte=0.5,lte=6"`
		Score         int      `json:"score" binding:"gte=0,lte=100"`
		PaybackYears  *float64 `json:"payback_years" binding:"omitempty,gte=0"`
		Place         string   `json:"place" binding:"required,max=200"`
	}
)
