package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spark-ngyn/backend/modules/auth/service"
	"github.com/spark-ngyn/backend/modules/user/dto"
	"github.com/spark-ngyn/backend/pkg/constants"
	"github.com/spark-ngyn/backend/pkg/utils"
)

func Authenticate(jwtService service.JWTService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")

		if authHeader == "" {
			response := utils.BuildResponseFailed(dto.MESSAGE_FAILED_PROSES_REQUEST, dto.MESSAGE_FAILED_TOKEN_NOT_FOUND, nil)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, response)
			return
		}

		token, isBearer := strings.CutPrefix(authHeader, "Bearer ")
		userID, role, err := "", "", error(nil)
		if isBearer {
			userID, role, err = jwtService.ParseToken(token)
		}
		// The role check keeps emailed one-time tokens from working as access tokens
		if !isBearer || err != nil || (role != constants.ENUM_ROLE_ADMIN && role != constants.ENUM_ROLE_USER) {
			response := utils.BuildResponseFailed(dto.MESSAGE_FAILED_PROSES_REQUEST, dto.MESSAGE_FAILED_TOKEN_NOT_VALID, nil)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, response)
			return
		}

		ctx.Set("user_id", userID)
		ctx.Set("role", role)
		ctx.Next()
	}
}

// AdminOnly must run after Authenticate.
func AdminOnly() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.GetString("role") != constants.ENUM_ROLE_ADMIN {
			response := utils.BuildResponseFailed(dto.MESSAGE_FAILED_PROSES_REQUEST, dto.MESSAGE_FAILED_DENIED_ACCESS, nil)
			ctx.AbortWithStatusJSON(http.StatusForbidden, response)
			return
		}
		ctx.Next()
	}
}
