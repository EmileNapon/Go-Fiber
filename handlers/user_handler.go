package handlers

import (
	"fmt"
	"log"
	"projet/database"

	"projet/models"

	"projet/utils"
	"time"

	"github.com/gofiber/fiber/v2"
)


func SendMessageHandler(c *fiber.Ctx) error {
	msg := new(models.Message)

	if err := c.BodyParser(msg); err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(utils.NewResponse("error", "Bad request", nil))
	}

	if msg.FromUserID == 0 || msg.ToUserID == 0 {
		return c.Status(fiber.StatusBadRequest).
			JSON(utils.NewResponse("error", "FromUserID et ToUserID doivent être valides", nil))
	}

	if err := database.DB.First(&models.User{}, msg.FromUserID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(utils.NewResponse("error", "Expéditeur non trouvé", nil))
	}
	if err := database.DB.First(&models.User{}, msg.ToUserID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(utils.NewResponse("error", "Destinataire non trouvé", nil))
	}

	if err := database.DB.Create(&msg).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).
			JSON(utils.NewResponse("error", "Impossible de créer le message", nil))
	}


	redisKey := fmt.Sprintf("user:%d:realtime:messages", msg.ToUserID)

	if _, err := utils.PushToList(redisKey, msg, 10*time.Minute); err != nil {
		log.Println("Redis realtime push error:", err)
	}

	utils.TrimList(redisKey, 100)

	return c.Status(fiber.StatusCreated).
		JSON(utils.NewResponse("success", "Message créé avec succès", msg))
}
