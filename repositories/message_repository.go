package repositories

import (
	"chat-app-webrtc/models"
	"chat-app-webrtc/repositories/db"
)

type MessageRepository interface {
	ReferenceRepository[models.Message]
}

type messageRepository struct {
	ReferenceRepositoryImpl[models.Message]
}

func ProvideMessageRepository(db *db.AppDB) MessageRepository {
	return &messageRepository{
		ReferenceRepositoryImpl: ReferenceRepositoryImpl[models.Message]{DB: db.DB},
	}
}
