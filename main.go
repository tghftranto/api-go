package main

import (
	"api-go/config"
	"api-go/controller"
	"api-go/middleware"
	"api-go/repository"
	"api-go/service"
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func main() {
	db, err := config.DbPorto()
	if err != nil {
		log.Fatal(err)
	}

	authRepository := repository.NewAuthRepository()
	ipWhitelistRepository := repository.NewIpWhitelistRepository()
	apiLogsRepository := repository.NewApiLogsRepository()
	clientRepository := repository.NewClientRepository()
	clientKeyRepository := repository.NewClientKeyRepository()
	userRepository := repository.NewUserRepository()
	refreshTokenRepository := repository.NewRefreshTokenRepository()
	masterProvinceRepository := repository.NewMasterProvinceRepository()

	authService := service.NewAuthService(authRepository, db)
	refreshTokenService := service.NewRefreshTokenService(refreshTokenRepository, db)
	masterProvinceService := service.NewMasterProvinceService(masterProvinceRepository, db)

	authController := controller.NewAuthController(authService)
	refreshTokenController := controller.NewRefreshTokenController(refreshTokenService)
	masterProvinceController := controller.NewMasterProvinceController(masterProvinceService)

	router := httprouter.New()

	router.POST(
		"/api/auth",
		middleware.LoggingMiddleware(config.DB, apiLogsRepository)(
			middleware.IPAuthMiddleware(ipWhitelistRepository)(
				middleware.TimestampMiddleware(
					middleware.AuthMiddleware(authController.Auth),
				),
			),
		),
	)

	router.POST(
		"/api/refresh_token",
		middleware.LoggingMiddleware(config.DB, apiLogsRepository)(
			middleware.ClientMiddleware(clientRepository, clientKeyRepository)(
				middleware.IPMiddleware(ipWhitelistRepository)(
					middleware.TimestampMiddleware(
						middleware.HMACMiddleware(refreshTokenController.RefreshToken, true, userRepository),
					),
				),
			),
		),
	)

	router.GET(
		"/api/province/get_all",
		middleware.LoggingMiddleware(config.DB, apiLogsRepository)(
			middleware.ClientMiddleware(clientRepository, clientKeyRepository)(
				middleware.IPMiddleware(ipWhitelistRepository)(
					middleware.TimestampMiddleware(
						middleware.HMACMiddleware(masterProvinceController.GetAll, false, userRepository),
					),
				),
			),
		),
	)

	err_http := http.ListenAndServe(":8080", router)
	if err_http != nil {
		log.Fatal(err)
	}
}
