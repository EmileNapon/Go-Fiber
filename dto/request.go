package dto

import "errors"

type SendMessageRequest struct {
	FromUserID uint   `json:"from_user_id" validate:"required"`
	ToUserID   uint   `json:"to_user_id" validate:"required"`
	Content    string `json:"content" validate:"required,min=1"`
}

// Validation simple
func ValidateSendMessage(req SendMessageRequest) error {
	if req.Content == "" {
		return errors.New("contenu vide")
	}
	if req.FromUserID == req.ToUserID {
		return errors.New("envoi à soi-même interdit")
	}
	return nil
}
