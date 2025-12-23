package main

import (
	"fmt"
	"log"
	"projet/database"
	"projet/handlers"
	"projet/middleware"
	"projet/utils"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()
	utils.InitRedis("localhost:6379") // met l'adresse de ton Redis

	// Vérifier la connexion
	pong, err := utils.RedisClient.Ping(utils.Ctx).Result()
	if err != nil {
		log.Fatal("Impossible de se connecter à Redis:", err)
	}
	fmt.Println("Redis connecté:", pong)

	app := fiber.New()
	app.Use(middleware.Logger())

	app.Post("/user1", handlers.SendMessageHandler)

	app.Listen(":3000")
}
