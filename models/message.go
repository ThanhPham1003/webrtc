package models

import (
	"chat-app-webrtc/dtos"
	"chat-app-webrtc/repositories/db"
	"chat-app-webrtc/utils"
	"time"
)

type Message struct {
	db.BaseModel
	SenderID   string    `gorm:"column:sender_id" json:"sender_id"`
	ReceiverID string    `gorm:"column:receiver_id" json:"receiver_id"`
	Content    string    `gorm:"column:content" json:"content"`
	Timestamp  time.Time `gorm:"column:timestamp" json:"timestamp"`
}

func (m Message) TableName() string {
	return "messages"
}

func (m Message) GetID() uint {
	return m.ID
}

func (m Message) ToJSON() *db.JSON {
	j := db.JSON{
		"id":          m.ID,
		"sender_id":   m.SenderID,
		"receiver_id": m.ReceiverID,
		"content":     m.Content,
		"timestamp":   m.Timestamp,
	}
	return &j
}

func (Message) GetFields() map[string]dtos.FieldInfo {
	return utils.GetCachedFields(Message{})
}
