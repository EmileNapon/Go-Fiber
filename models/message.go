package models

import (
    "time"

    "github.com/google/uuid"
    "gorm.io/gorm"
)

// MessageStatus enum
type MessageStatus string

const (
    Pending   MessageStatus = "Pending"
    Sent      MessageStatus = "Sent"
    Delivered MessageStatus = "Delivered"
    Read      MessageStatus = "Read"
)

// Message model
type Message struct {
    ID         uint           `gorm:"primaryKey"`
    MessageID  string         `gorm:"uniqueIndex;not null"`
    FromUserID uint           `json:"from_user_id"`
    FromUser   User           `gorm:"foreignKey:FromUserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
    ToUserID   uint           `json:"to_user_id"`
    ToUser     User           `gorm:"foreignKey:ToUserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
    Timestamp  time.Time      `json:"timestamp" gorm:"autoCreateTime"`
    Status     MessageStatus  `json:"status"`
    IsOffline  bool           `json:"is_offline"`
    Text       string         `json:"text"`
}

// BeforeCreate hook
func (m *Message) BeforeCreate(tx *gorm.DB) (err error) {
    if m.MessageID == "" {
        m.MessageID = uuid.NewString()
    }
    if m.Status == "" {
        m.Status = Pending
    }
    return
}

// Methods to update status
func (m *Message) MarkAsPending() {
    m.Status = Pending
}

func (m *Message) MarkAsSent() {
    m.Status = Sent
}

func (m *Message) MarkAsDelivered() {
    m.Status = Delivered
}

func (m *Message) MarkAsRead() {
    m.Status = Read
}
