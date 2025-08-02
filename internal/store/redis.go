package store

import (
	"context"

	"github.com/go-redis/redis/v8"
)

type Store interface {
	Save(key string, val []byte) error
	Load(key string) ([]byte, error)
}

type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore() *RedisStore {
	return &RedisStore{
		rdb: redis.NewClient(&redis.Options{Addr: "localhost:6379"}),
	}
}

func (r *RedisStore) Save(key string, val []byte) error {
	return r.rdb.Set(context.Background(), key, val, 0).Err()
}

func (r *RedisStore) Load(key string) ([]byte, error) {
	return r.rdb.Get(context.Background(), key).Bytes()
}
