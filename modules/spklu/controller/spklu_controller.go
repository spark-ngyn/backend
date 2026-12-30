package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spark-ngyn/backend/modules/spklu/dto"
	"github.com/spark-ngyn/backend/modules/spklu/service"
	"github.com/spark-ngyn/backend/pkg/utils"
)

type (
	SpkluController interface {
		GetDataset(ctx *gin.Context)
		GetWeights(ctx *gin.Context)
		SaveWeights(ctx *gin.Context)
		ResetWeights(ctx *gin.Context)
		GetScenarios(ctx *gin.Context)
		CreateScenario(ctx *gin.Context)
		DeleteScenario(ctx *gin.Context)
	}

	spkluController struct {
		spkluService service.SpkluService
	}
)

func NewSpkluController(s service.SpkluService) SpkluController {
	return &spkluController{spkluService: s}
}

// respond writes the shared envelope: data on success, a status that fits the error otherwise.
func respond(ctx *gin.Context, successStatus int, success string, failed string, data any, err error) {
	if err == nil {
		ctx.JSON(successStatus, utils.BuildResponseSuccess(success, data))
		return
	}
	status, detail := http.StatusInternalServerError, "internal server error"
	switch {
	case errors.Is(err, dto.ErrScenarioNotFound):
		status, detail = http.StatusNotFound, err.Error()
	case errors.Is(err, dto.ErrRegionNotFound):
		status, detail = http.StatusBadRequest, err.Error()
	case errors.Is(err, dto.ErrDatasetEmpty):
		status, detail = http.StatusServiceUnavailable, err.Error()
	default:
		_ = ctx.Error(err) // logged by Gin; the client only sees a generic message
	}
	ctx.AbortWithStatusJSON(status, utils.BuildResponseFailed(failed, detail, nil))
}

func badBody(ctx *gin.Context, err error) {
	ctx.AbortWithStatusJSON(http.StatusBadRequest,
		utils.BuildResponseFailed(dto.MESSAGE_FAILED_GET_DATA_FROM_BODY, err.Error(), nil))
}

func (c *spkluController) GetDataset(ctx *gin.Context) {
	data, err := c.spkluService.GetDataset(ctx.Request.Context())
	respond(ctx, http.StatusOK, dto.MESSAGE_SUCCESS_GET_DATASET, dto.MESSAGE_FAILED_GET_DATASET, data, err)
}

func (c *spkluController) GetWeights(ctx *gin.Context) {
	weights, err := c.spkluService.GetWeights(ctx.Request.Context(), ctx.GetString("user_id"))
	respond(ctx, http.StatusOK, dto.MESSAGE_SUCCESS_GET_WEIGHTS, dto.MESSAGE_FAILED_GET_WEIGHTS, weights, err)
}

func (c *spkluController) SaveWeights(ctx *gin.Context) {
	var req dto.WeightsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		badBody(ctx, err)
		return
	}
	weights, err := c.spkluService.SaveWeights(ctx.Request.Context(), ctx.GetString("user_id"), req)
	respond(ctx, http.StatusOK, dto.MESSAGE_SUCCESS_SAVE_WEIGHTS, dto.MESSAGE_FAILED_SAVE_WEIGHTS, weights, err)
}

func (c *spkluController) ResetWeights(ctx *gin.Context) {
	err := c.spkluService.ResetWeights(ctx.Request.Context(), ctx.GetString("user_id"))
	respond(ctx, http.StatusOK, dto.MESSAGE_SUCCESS_RESET_WEIGHTS, dto.MESSAGE_FAILED_RESET_WEIGHTS, nil, err)
}

func (c *spkluController) GetScenarios(ctx *gin.Context) {
	scenarios, err := c.spkluService.GetScenarios(ctx.Request.Context(), ctx.GetString("user_id"))
	respond(ctx, http.StatusOK, dto.MESSAGE_SUCCESS_GET_SCENARIOS, dto.MESSAGE_FAILED_GET_SCENARIOS, scenarios, err)
}

func (c *spkluController) CreateScenario(ctx *gin.Context) {
	var req dto.ScenarioRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		badBody(ctx, err)
		return
	}
	scenario, err := c.spkluService.CreateScenario(ctx.Request.Context(), ctx.GetString("user_id"), req)
	respond(ctx, http.StatusCreated, dto.MESSAGE_SUCCESS_CREATE_SCENARIO, dto.MESSAGE_FAILED_CREATE_SCENARIO, scenario, err)
}

func (c *spkluController) DeleteScenario(ctx *gin.Context) {
	err := c.spkluService.DeleteScenario(ctx.Request.Context(), ctx.GetString("user_id"), ctx.Param("id"))
	respond(ctx, http.StatusOK, dto.MESSAGE_SUCCESS_DELETE_SCENARIO, dto.MESSAGE_FAILED_DELETE_SCENARIO, nil, err)
}
