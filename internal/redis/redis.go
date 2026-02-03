package redis

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"
)

var (
	RDB *redis.Client
	ctx = context.Background()
)

func Init() {
	db, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

	addr := fmt.Sprintf(
		"%s:%s",
		os.Getenv("REDIS_HOST"),
		os.Getenv("REDIS_PORT"),
	)

	RDB = redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   db,
	})
}

func Dequeue() (string, error) {
	res, err := RDB.BRPop(ctx, 0, "transfer_queue").Result()
	if err != nil {
		return "", err
	}
	return res[1], nil
}

func Enqueue(id string) error {
	return RDB.LPush(ctx, "transfer_queue", id).Err()
}
