package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/do"
	"github.com/spark-ngyn/backend/database/entities"
	authService "github.com/spark-ngyn/backend/modules/auth/service"
	"github.com/spark-ngyn/backend/modules/spklu"
	"github.com/spark-ngyn/backend/modules/spklu/controller"
	"github.com/spark-ngyn/backend/modules/spklu/dto"
	"github.com/spark-ngyn/backend/modules/spklu/service"
	"github.com/spark-ngyn/backend/pkg/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// fakeRepository keeps weights and scenarios in memory.
type fakeRepository struct {
	seeded    bool
	weights   map[string]entities.ScoreWeight
	scenarios []entities.SimulationScenario
}

func (r *fakeRepository) GetDataset(context.Context) (dto.DatasetResponse, error) {
	if !r.seeded {
		return dto.DatasetResponse{}, gorm.ErrRecordNotFound
	}
	return dto.DatasetResponse{Regions: []entities.Region{{ID: "sby-barat"}}}, nil
}

func (r *fakeRepository) RegionExists(_ context.Context, id string) (bool, error) {
	return id == "sby-barat", nil
}

func (r *fakeRepository) GetWeights(_ context.Context, userID string) (*entities.ScoreWeight, error) {
	if w, ok := r.weights[userID]; ok {
		return &w, nil
	}
	return nil, nil
}

func (r *fakeRepository) SaveWeights(_ context.Context, w entities.ScoreWeight) error {
	r.weights[w.UserID.String()] = w
	return nil
}

func (r *fakeRepository) DeleteWeights(_ context.Context, userID string) error {
	delete(r.weights, userID)
	return nil
}

func (r *fakeRepository) GetScenarios(_ context.Context, userID string) ([]entities.SimulationScenario, error) {
	own := []entities.SimulationScenario{}
	for _, s := range r.scenarios {
		if s.UserID.String() == userID {
			own = append(own, s)
		}
	}
	return own, nil
}

func (r *fakeRepository) CreateScenario(_ context.Context, s entities.SimulationScenario) (entities.SimulationScenario, error) {
	s.ID = uuid.New()
	r.scenarios = append(r.scenarios, s)
	return s, nil
}

func (r *fakeRepository) DeleteScenario(_ context.Context, userID string, id string) (bool, error) {
	for i, s := range r.scenarios {
		if s.ID.String() == id && s.UserID.String() == userID {
			r.scenarios = append(r.scenarios[:i], r.scenarios[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

type testAPI struct {
	server *gin.Engine
	jwt    authService.JWTService
	repo   *fakeRepository
}

func newAPI(t *testing.T) testAPI {
	t.Setenv("JWT_SECRET", "test-secret")
	gin.SetMode(gin.TestMode)

	repo := &fakeRepository{seeded: true, weights: map[string]entities.ScoreWeight{}}
	jwt := authService.NewJWTService()
	injector := do.New()
	do.ProvideNamedValue(injector, constants.JWTService, jwt)
	do.ProvideValue(injector, controller.NewSpkluController(service.NewSpkluService(repo)))

	server := gin.New()
	spklu.RegisterRoutes(server, injector)
	return testAPI{server: server, jwt: jwt, repo: repo}
}

// call sends a request as userID ("" sends no token) and returns the status and the data field.
func (a testAPI) call(method, path, userID, body string) (int, json.RawMessage) {
	req := httptest.NewRequest(method, "/api/spklu"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if userID != "" {
		req.Header.Set("Authorization", "Bearer "+a.jwt.GenerateAccessToken(userID, constants.ENUM_ROLE_USER))
	}
	res := httptest.NewRecorder()
	a.server.ServeHTTP(res, req)
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(res.Body.Bytes(), &envelope)
	return res.Code, envelope.Data
}

const validScenario = `{"region_id":"sby-barat","name":"Skenario 1","station_type":"standar","lat":-7.28,"lng":112.66,
	"dc":2,"ac":1,"margin_rp":900,"invest_billion":null,"score":78,"payback_years":null,"place":"Lontar"}`

func TestRoutes_RequireAccessToken(t *testing.T) {
	api := newAPI(t)
	for _, path := range []string{"/dataset", "/weights", "/scenarios"} {
		status, _ := api.call(http.MethodGet, path, "", "")
		assert.Equal(t, http.StatusUnauthorized, status, path)
	}
}

func TestDataset_NotSeeded(t *testing.T) {
	api := newAPI(t)
	api.repo.seeded = false
	status, _ := api.call(http.MethodGet, "/dataset", uuid.NewString(), "")
	assert.Equal(t, http.StatusServiceUnavailable, status)
}

func TestWeights_SaveReadReset(t *testing.T) {
	api := newAPI(t)
	user := uuid.NewString()
	const weights = `{"market":{"demand":55,"gap":30,"access":15,"queue":0},"invest":{"economics":40,"grid":30,"land":20,"partner":10}}`

	status, data := api.call(http.MethodGet, "/weights", user, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, []string{"", "null"}, string(data), "no saved weights means the defaults")

	status, _ = api.call(http.MethodPut, "/weights", user, weights)
	require.Equal(t, http.StatusOK, status)
	_, data = api.call(http.MethodGet, "/weights", user, "")
	var saved entities.ScoreWeight
	require.NoError(t, json.Unmarshal(data, &saved))
	assert.Equal(t, entities.MarketWeights{Demand: 55, Gap: 30, Access: 15}, saved.Market)
	assert.Equal(t, entities.InvestWeights{Economics: 40, Grid: 30, Land: 20, Partner: 10}, saved.Invest)

	_, data = api.call(http.MethodGet, "/weights", uuid.NewString(), "")
	assert.Contains(t, []string{"", "null"}, string(data), "weights are per user")

	status, _ = api.call(http.MethodDelete, "/weights", user, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Empty(t, api.repo.weights)
}

func TestWeights_RejectsInvalid(t *testing.T) {
	api := newAPI(t)
	for _, body := range []string{
		`{"market":{"demand":101}, "invest":{}}`,
		`{"market":{"demand":-5}, "invest":{}}`,
		`{"market":{"demand":40}}`,
		`{`,
	} {
		status, _ := api.call(http.MethodPut, "/weights", uuid.NewString(), body)
		assert.Equal(t, http.StatusBadRequest, status, body)
	}
}

func TestScenario_OnlyOwnerCanSeeAndDelete(t *testing.T) {
	api := newAPI(t)
	owner, other := uuid.NewString(), uuid.NewString()

	status, data := api.call(http.MethodPost, "/scenarios", owner, validScenario)
	require.Equal(t, http.StatusCreated, status)
	var created entities.SimulationScenario
	require.NoError(t, json.Unmarshal(data, &created))
	path := "/scenarios/" + created.ID.String()

	_, data = api.call(http.MethodGet, "/scenarios", other, "")
	assert.JSONEq(t, `[]`, string(data))
	status, _ = api.call(http.MethodDelete, path, other, "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.Len(t, api.repo.scenarios, 1)

	status, _ = api.call(http.MethodDelete, path, owner, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Empty(t, api.repo.scenarios)
}

func TestScenario_RejectsInvalid(t *testing.T) {
	api := newAPI(t)
	for old, bad := range map[string]string{
		`"region_id":"sby-barat"`:  `"region_id":"unknown"`,
		`"station_type":"standar"`: `"station_type":"x"`,
		`"dc":2`:                   `"dc":99`,
		`"margin_rp":900`:          `"margin_rp":1`,
		`"lat":-7.28`:              `"lat":-97`,
	} {
		status, _ := api.call(http.MethodPost, "/scenarios", uuid.NewString(), strings.Replace(validScenario, old, bad, 1))
		assert.Equal(t, http.StatusBadRequest, status, bad)
	}
	status, _ := api.call(http.MethodDelete, "/scenarios/not-a-uuid", uuid.NewString(), "")
	assert.Equal(t, http.StatusNotFound, status)
}
