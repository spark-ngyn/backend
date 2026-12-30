package providers

import (
	"github.com/samber/do"
	"github.com/spark-ngyn/backend/config"
	authController "github.com/spark-ngyn/backend/modules/auth/controller"
	authRepo "github.com/spark-ngyn/backend/modules/auth/repository"
	authService "github.com/spark-ngyn/backend/modules/auth/service"
	spkluController "github.com/spark-ngyn/backend/modules/spklu/controller"
	spkluRepo "github.com/spark-ngyn/backend/modules/spklu/repository"
	spkluService "github.com/spark-ngyn/backend/modules/spklu/service"
	userController "github.com/spark-ngyn/backend/modules/user/controller"
	"github.com/spark-ngyn/backend/modules/user/repository"
	userService "github.com/spark-ngyn/backend/modules/user/service"
	"github.com/spark-ngyn/backend/pkg/constants"
	"gorm.io/gorm"
)

func InitDatabase(injector *do.Injector) {
	do.ProvideNamed(injector, constants.DB, func(i *do.Injector) (*gorm.DB, error) {
		return config.SetUpDatabaseConnection(), nil
	})
}

func RegisterDependencies(injector *do.Injector) {
	InitDatabase(injector)

	do.ProvideNamed(injector, constants.JWTService, func(i *do.Injector) (authService.JWTService, error) {
		return authService.NewJWTService(), nil
	})

	db := do.MustInvokeNamed[*gorm.DB](injector, constants.DB)
	jwtService := do.MustInvokeNamed[authService.JWTService](injector, constants.JWTService)

	userRepository := repository.NewUserRepository(db)
	refreshTokenRepository := authRepo.NewRefreshTokenRepository(db)

	userService := userService.NewUserService(userRepository, db)
	spkluService := spkluService.NewSpkluService(spkluRepo.NewSpkluRepository(db))
	authService := authService.NewAuthService(userRepository, refreshTokenRepository, jwtService, db)

	do.Provide(
		injector, func(i *do.Injector) (userController.UserController, error) {
			return userController.NewUserController(i, userService), nil
		},
	)

	do.Provide(
		injector, func(i *do.Injector) (authController.AuthController, error) {
			return authController.NewAuthController(i, authService), nil
		},
	)

	do.Provide(
		injector, func(i *do.Injector) (spkluController.SpkluController, error) {
			return spkluController.NewSpkluController(spkluService), nil
		},
	)
}
