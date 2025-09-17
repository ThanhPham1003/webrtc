package models

import (
	"chat-app-webrtc/dtos"
	"chat-app-webrtc/repositories/db"
	"chat-app-webrtc/utils"
)

type User struct {
	db.BaseModel
	UserEmail string `gorm:"column:user_email;not null" json:"user_email"`
	Password  string `gorm:"column:password;not null" json:"password"`
}

func (m User) TableName() string {
	return "users"
}

func (m User) GetID() uint {
	return m.ID
}

func (m User) ToJSON() *db.JSON {
	j := db.JSON{
		"id":         m.ID,
		"user_email": m.UserEmail,
		"password":   m.Password,
	}
	return &j
}

func (User) GetFields() map[string]dtos.FieldInfo {
	return utils.GetCachedFields(User{})
}
