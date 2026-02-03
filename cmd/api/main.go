package main

import (
	"log"

	"money-transfer/internal/db"
	"money-transfer/internal/handler"
	"money-transfer/internal/redis"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	db.InitPostgres()
	redis.Init()

	r := gin.Default()
	r.POST("/transfer", handler.Transfer)

	log.Println("API running on :8080")
	r.Run(":8080")
}
