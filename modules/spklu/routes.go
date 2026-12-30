package spklu

import (
	"github.com/gin-gonic/gin"
	"github.com/samber/do"
	"github.com/spark-ngyn/backend/middlewares"
	"github.com/spark-ngyn/backend/modules/auth/service"
	"github.com/spark-ngyn/backend/modules/spklu/controller"
	"github.com/spark-ngyn/backend/pkg/constants"
)

func RegisterRoutes(server *gin.Engine, injector *do.Injector) {
	spkluController := do.MustInvoke[controller.SpkluController](injector)
	jwtService := do.MustInvokeNamed[service.JWTService](injector, constants.JWTService)

	spkluRoutes := server.Group("/api/spklu", middlewares.Authenticate(jwtService))
	{
		spkluRoutes.GET("/dataset", spkluController.GetDataset)
		spkluRoutes.GET("/weights", spkluController.GetWeights)
		spkluRoutes.PUT("/weights", spkluController.SaveWeights)
		spkluRoutes.DELETE("/weights", spkluController.ResetWeights)
		spkluRoutes.GET("/scenarios", spkluController.GetScenarios)
		spkluRoutes.POST("/scenarios", spkluController.CreateScenario)
		spkluRoutes.DELETE("/scenarios/:id", spkluController.DeleteScenario)
	}
}
