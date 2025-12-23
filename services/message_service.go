package services

import (


    "projet/database"
    "projet/models"

    "github.com/google/uuid"
)

// SendMessage est le service pour créer un message
func SendMessage(fromUserID, toUserID uint, content string) (*models.Message, error) {

    msg := &models.Message{
        MessageID:  uuid.NewString(),
        FromUserID: fromUserID,
        ToUserID:   toUserID,
        Text:    content,
    }
    msg.MarkAsSent()

    // Persistance en base
    if err := database.DB.Create(msg).Error; err != nil {
        return nil, err
    }

    return msg, nil
}
