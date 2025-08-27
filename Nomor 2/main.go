package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"time"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type UserRecord struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Username string `json:"username"`
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Token    string `json:"token,omitempty"`
}

func sha1Hex(s string) string {
	h := sha1.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

func main() {
	redisAddr := getenv("REDIS_ADDR", "127.0.0.1:6379")
	redisPass := getenv("REDIS_PASS", "")
	redisDB := getenvInt("REDIS_DB", 0)
	appPort := getenv("APP_PORT", "3000")

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPass,
		DB:       redisDB,
	})
	ctx := context.Background()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect redis: %v", err)
	}

	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"status": "ok"})
	})

	app.Post("/login", func(c *fiber.Ctx) error {
		var req LoginRequest
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
		}
		if req.Username == "" || req.Password == "" {
			return fiber.NewError(fiber.StatusBadRequest, "username and password are required")
		}

		key := "login_" + req.Username

		rctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		raw, err := rdb.Get(rctx, key).Result()
		if err == redis.Nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials")
		}
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "redis error")
		}

		var rec UserRecord
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "user record corrupted")
		}

		if sha1Hex(req.Password) != rec.Password {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials")
		}

		resp := LoginResponse{
			Username: req.Username,
			Realname: rec.Realname,
			Email:    rec.Email,
			Token: "12345678",
		}
		return c.Status(200).JSON(resp)
	})

	log.Printf("listening on :%s ...", appPort)
	log.Fatal(app.Listen(":" + appPort))
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		var x int
		_, _ = fmt.Sscanf(v, "%d", &x)
		return x
	}
	return def
}
