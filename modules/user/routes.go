package user

import (
	"github.com/gin-gonic/gin"
	"github.com/samber/do"
	"github.com/spark-ngyn/backend/middlewares"
	"github.com/spark-ngyn/backend/modules/auth/service"
	"github.com/spark-ngyn/backend/modules/user/controller"
	"github.com/spark-ngyn/backend/pkg/constants"
)

func RegisterRoutes(server *gin.Engine, injector *do.Injector) {
	userController := do.MustInvoke[controller.UserController](injector)
	jwtService := do.MustInvokeNamed[service.JWTService](injector, constants.JWTService)

	userRoutes := server.Group("/api/user", middlewares.Authenticate(jwtService))
	{
		userRoutes.GET("", middlewares.AdminOnly(), userController.GetAllUser)
		userRoutes.GET("/me", userController.Me)
		userRoutes.PUT("/me", userController.Update)
		userRoutes.DELETE("/me", userController.Delete)
	}
}
