package dto

type SendMessageResponse struct {
    MessageID string `json:"message_id"`
    Status    string `json:"status"`
    Timestamp string `json:"timestamp"`
}
