package main

import (
	"log"
	"net/http"
	"wallet-service/internal/config"
	"wallet-service/internal/db"
	"wallet-service/internal/handler"
	"wallet-service/internal/repository"
	"wallet-service/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Ошибка конфига: %v", err)
	}
	router := gin.Default()

	pool, err := db.ConnectPostgres(cfg.DBURL)
	if err != nil {
		log.Fatalf("Не удалось подключиться к бд: %v", err)
	}
	defer pool.Close()
	log.Println("Подключение к бд прошло успешно")

	walletRepo := repository.NewWalletRepository(pool)
	walletService := service.NewWalletService(walletRepo)
	walletHandler := handler.NewWalletHandler(walletService)

	router.GET("/ping", pingHandler)
	router.POST("/wallets", walletHandler.PostCreateWallet)
	router.GET("/wallets/:id", walletHandler.GetWalletByID)
	router.GET("/users/:user_id/wallets", walletHandler.GetWalletsByUserID)
	router.GET("/users/:user_id/wallets/:asset_symbol", walletHandler.GetWalletByUserIDAndAsset)

	log.Printf("Сервер запускается на %s", cfg.ServerAddr)
	if err := router.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}

func pingHandler(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}
