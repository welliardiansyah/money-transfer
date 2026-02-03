package main

import (
	"context"
	"log"
	"math/rand"
	"time"

	"money-transfer/internal/db"
	"money-transfer/internal/redis"
	"money-transfer/internal/repository"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	db.InitPostgres()
	redis.Init()

	rand.Seed(time.Now().UnixNano())
	log.Println("Worker started")

	trxRepo := repository.TransactionRepository{DB: db.DB}
	merchantRepo := repository.MerchantRepository{DB: db.DB}

	for {
		id, err := redis.Dequeue()
		if err != nil {
			time.Sleep(time.Second)
			continue
		}

		time.Sleep(time.Duration(rand.Intn(2000)) * time.Millisecond)
		success := rand.Intn(100) < 80

		ctx := context.Background()
		tx, _ := db.DB.BeginTx(ctx, nil)

		if success {
			trxRepo.UpdateStatus(ctx, tx, id, "SUCCESS")
		} else {
			amount, _ := trxRepo.GetAmount(ctx, tx, id)
			trxRepo.UpdateStatus(ctx, tx, id, "FAILED")
			merchantRepo.AddBalance(ctx, tx, amount)
		}

		tx.Commit()
	}
}
