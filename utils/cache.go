package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()
var RedisClient *redis.Client

func InitRedis(addr string) {
	RedisClient = redis.NewClient(&redis.Options{Addr: addr})
}

func SetCache(key string, value any, ttl time.Duration) error {
	fmt.Println("REDIS WRITE =>", key, value)
	return RedisClient.Set(Ctx, key, value, ttl).Err()
}

func GetCache(key string) (string, error) {
	return RedisClient.Get(Ctx, key).Result()
}



func PushToList(key string, msg any, ttl time.Duration) (string, error) {
	// 1️⃣ Sérialiser le message en JSON
	data, err := json.Marshal(msg)
	if err != nil {
		return "", err
	}

	// 2️⃣ Push dans la liste (RPUSH = ordre chronologique)
	if err := RedisClient.RPush(Ctx, key, data).Err(); err != nil {
		return "", err
	}

	// 3️⃣ Appliquer le TTL (seulement s’il n’existe pas déjà)
	if err := RedisClient.Expire(Ctx, key, ttl).Err(); err != nil {
		return "", err
	}

	return "OK", nil
}



func TrimList(key string, max int64) error {
	if max <= 0 {
		return nil
	}
	return RedisClient.LTrim(Ctx, key, 0, max-1).Err()
}


var connections = make(map[uint]*websocket.Conn)

func BroadcastToUser(userID uint, msg any) {
	conn, ok := connections[userID]
	if !ok {
		return // utilisateur hors ligne
	}

	data, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, data)
}
