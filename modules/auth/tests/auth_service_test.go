package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/spark-ngyn/backend/database/entities"
	"github.com/spark-ngyn/backend/middlewares"
	"github.com/spark-ngyn/backend/modules/auth/dto"
	authRepo "github.com/spark-ngyn/backend/modules/auth/repository"
	"github.com/spark-ngyn/backend/modules/auth/service"
	userDto "github.com/spark-ngyn/backend/modules/user/dto"
	"github.com/spark-ngyn/backend/modules/user/repository"
	"github.com/spark-ngyn/backend/pkg/constants"
	"github.com/spark-ngyn/backend/pkg/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// The fakes embed the interface, so a call the test does not expect panics.
type fakeUsers struct {
	repository.UserRepository
	user entities.User
}

func (f *fakeUsers) GetUserByIdentifier(_ context.Context, _ *gorm.DB, id string) (entities.User, error) {
	if id == f.user.Email || (f.user.Nip != nil && id == *f.user.Nip) {
		return f.user, nil
	}
	return entities.User{}, gorm.ErrRecordNotFound
}

type fakeRefreshTokens struct {
	authRepo.RefreshTokenRepository
	tokens map[string]entities.RefreshToken
}

func (f *fakeRefreshTokens) Create(_ context.Context, _ *gorm.DB, t entities.RefreshToken) (entities.RefreshToken, error) {
	f.tokens[t.Token] = t
	return t, nil
}

func (f *fakeRefreshTokens) FindByToken(_ context.Context, _ *gorm.DB, token string) (entities.RefreshToken, error) {
	if t, ok := f.tokens[token]; ok {
		return t, nil
	}
	return entities.RefreshToken{}, gorm.ErrRecordNotFound
}

func (f *fakeRefreshTokens) DeleteByToken(_ context.Context, _ *gorm.DB, token string) error {
	delete(f.tokens, token)
	return nil
}

func newAuth(t *testing.T) (service.AuthService, service.JWTService, *fakeRefreshTokens) {
	t.Setenv("JWT_SECRET", "test-secret")
	hash, err := helpers.HashPassword("rahasia-123")
	require.NoError(t, err)
	nip := "9112345"
	users := &fakeUsers{user: entities.User{
		ID: uuid.New(), Email: "user@example.com", Nip: &nip, Password: hash, Role: constants.ENUM_ROLE_USER,
	}}
	tokens := &fakeRefreshTokens{tokens: map[string]entities.RefreshToken{}}
	jwt := service.NewJWTService()
	return service.NewAuthService(users, tokens, jwt, nil), jwt, tokens
}

func TestLogin_ByEmailOrNip(t *testing.T) {
	auth, _, _ := newAuth(t)
	for _, id := range []string{"user@example.com", "9112345"} {
		res, err := auth.Login(context.Background(), userDto.UserLoginRequest{Identifier: id, Password: "rahasia-123"})
		require.NoError(t, err, id)
		assert.NotEmpty(t, res.AccessToken)
	}
}

func TestLogin_SameErrorForUnknownUserAndWrongPassword(t *testing.T) {
	auth, _, _ := newAuth(t)
	_, wrongPassword := auth.Login(context.Background(), userDto.UserLoginRequest{Identifier: "user@example.com", Password: "salah"})
	_, unknown := auth.Login(context.Background(), userDto.UserLoginRequest{Identifier: "none@example.com", Password: "salah"})
	assert.ErrorIs(t, wrongPassword, dto.ErrInvalidCredentials)
	assert.ErrorIs(t, unknown, dto.ErrInvalidCredentials)
}

func TestRefreshToken_ExpiryAndLogout(t *testing.T) {
	auth, _, tokens := newAuth(t)
	ctx := context.Background()
	res, err := auth.Login(ctx, userDto.UserLoginRequest{Identifier: "9112345", Password: "rahasia-123"})
	require.NoError(t, err)
	req := dto.RefreshTokenRequest{RefreshToken: res.RefreshToken}

	again, err := auth.RefreshToken(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, res.RefreshToken, again.RefreshToken, "parallel refreshes must all keep working")

	expired := tokens.tokens[res.RefreshToken]
	expired.ExpiresAt = time.Now().Add(-time.Minute)
	tokens.tokens[res.RefreshToken] = expired
	_, err = auth.RefreshToken(ctx, req)
	assert.ErrorIs(t, err, dto.ErrRefreshTokenExpired)

	res, err = auth.Login(ctx, userDto.UserLoginRequest{Identifier: "9112345", Password: "rahasia-123"})
	require.NoError(t, err)
	req.RefreshToken = res.RefreshToken
	require.NoError(t, auth.Logout(ctx, req))
	_, err = auth.RefreshToken(ctx, req)
	assert.ErrorIs(t, err, dto.ErrRefreshTokenNotFound)
}

func TestTokens_OnlyWorkForTheirPurpose(t *testing.T) {
	auth, jwt, _ := newAuth(t)
	gin.SetMode(gin.TestMode)
	server := gin.New()
	server.GET("/user", middlewares.Authenticate(jwt), func(c *gin.Context) { c.Status(http.StatusOK) })
	server.GET("/admin", middlewares.Authenticate(jwt), middlewares.AdminOnly(), func(c *gin.Context) { c.Status(http.StatusOK) })

	status := func(path, role string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+jwt.GenerateAccessToken(uuid.NewString(), role))
		res := httptest.NewRecorder()
		server.ServeHTTP(res, req)
		return res.Code
	}
	assert.Equal(t, http.StatusOK, status("/user", constants.ENUM_ROLE_USER))
	assert.Equal(t, http.StatusUnauthorized, status("/user", constants.TOKEN_PASSWORD_RESET))
	assert.Equal(t, http.StatusUnauthorized, status("/user", constants.TOKEN_VERIFY_EMAIL))
	assert.Equal(t, http.StatusForbidden, status("/admin", constants.ENUM_ROLE_USER))
	assert.Equal(t, http.StatusOK, status("/admin", constants.ENUM_ROLE_ADMIN))

	access := jwt.GenerateAccessToken(uuid.NewString(), constants.ENUM_ROLE_USER)
	err := auth.ResetPassword(context.Background(), dto.ResetPasswordRequest{Token: access, NewPassword: "sandi-baru-1"})
	assert.ErrorIs(t, err, dto.ErrPasswordResetToken)
}
