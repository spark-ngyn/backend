package constants

const (
	ENUM_ROLE_ADMIN = "admin"
	ENUM_ROLE_USER  = "user"

	// Purposes of the one-time tokens sent by email; never valid as an access token
	TOKEN_VERIFY_EMAIL   = "verification"
	TOKEN_PASSWORD_RESET = "password_reset"

	ENUM_RUN_PRODUCTION = "production"
	ENUM_RUN_TESTING    = "testing"

	ENUM_PAGINATION_PER_PAGE = 10
	ENUM_PAGINATION_PAGE     = 1

	DB         = "db"
	JWTService = "JWTService"
)
