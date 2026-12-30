package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/samber/do"
	"github.com/spark-ngyn/backend/middlewares"
	"github.com/spark-ngyn/backend/modules/auth/controller"
	"github.com/spark-ngyn/backend/modules/auth/service"
	"github.com/spark-ngyn/backend/pkg/constants"
)

func RegisterRoutes(server *gin.Engine, injector *do.Injector) {
	authController := do.MustInvoke[controller.AuthController](injector)
	jwtService := do.MustInvokeNamed[service.JWTService](injector, constants.JWTService)

	authRoutes := server.Group("/api/auth")
	{
		// Accounts are handed out by an admin; there is no public sign-up
		authRoutes.POST("/register", middlewares.Authenticate(jwtService), middlewares.AdminOnly(), authController.Register)
		authRoutes.POST("/login", authController.Login)
		authRoutes.POST("/refresh", authController.RefreshToken)
		authRoutes.POST("/logout", authController.Logout)
		authRoutes.POST("/send-verification-email", authController.SendVerificationEmail)
		authRoutes.POST("/verify-email", authController.VerifyEmail)
		authRoutes.POST("/send-password-reset", authController.SendPasswordReset)
		authRoutes.POST("/reset-password", authController.ResetPassword)
	}
}
