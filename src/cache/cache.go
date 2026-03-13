package cache

import (
	"bytes"
	"context"
	"encoding/gob"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()
var rdb *redis.Client
var EXPMIN int

func InitRedis() {
	err := godotenv.Load(".env")
	REDIS_ADDR := os.Getenv("REDIS_ADDR")
	EXPMIN, _ = strconv.Atoi(os.Getenv("CACHE_EXP"))
	if err != nil {
		log.Print("Could not load .env in module cache")
	}
	rdb = redis.NewClient(&redis.Options{
		Addr:     REDIS_ADDR,
		PoolSize: 1000,
		Password: "",
		DB:       0,
	})
	err = rdb.Ping(ctx).Err()
	if err != nil {
		log.Print("Could not connect with redis")
	} else {
		log.Print("Cache ready")
	}

}

func GetFromCache[T any](key string) (out T, err error) {
	val, err := rdb.Get(ctx, key).Bytes()
	if err != nil {
		return out, err
	}
	out, err = decode[T](val)
	go rdb.Expire(ctx, key, time.Minute*time.Duration(EXPMIN))
	return out, err
}

func GetFromCacheOpt[T any](key string, decode func([]byte) T) (out T, err error) {
	val, err := rdb.Get(ctx, key).Bytes()
	if err != nil {
		return out, err
	}
	out = decode(val)
	return out, nil
}

func SetCache[T any](key string, value T) {
	encoded, err := encode(value)
	if err != nil {
		return
	}
	rdb.Set(ctx, key, encoded, time.Minute*time.Duration(EXPMIN))
}

func encode[T any](value T) (out []byte, err error) {
	var buf bytes.Buffer
	err = gob.NewEncoder(&buf).Encode(value)
	return buf.Bytes(), err
}

func decode[T any](binary []byte) (out T, err error) {
	err = gob.NewDecoder(bytes.NewBuffer(binary)).Decode(&out)
	return
}
