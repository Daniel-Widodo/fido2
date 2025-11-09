package repository

import (
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	Client *redis.Client
}

func (r *RedisCache) Connect(address string, password string, db int) {
	client := redis.NewClient(&redis.Options{
		Addr:     address,
		Password: password,
		DB:       db,
	})

	r.Client = client
}
