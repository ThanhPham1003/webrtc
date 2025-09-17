package repositories

import (
	"chat-app-webrtc/models"
	"chat-app-webrtc/repositories/db"
)

type UserRepository interface {
	ReferenceRepository[models.User]
}

type userRepository struct {
	ReferenceRepositoryImpl[models.User]
}

func ProvideUserRepository(db *db.AppDB) UserRepository {
	return &userRepository{
		ReferenceRepositoryImpl: ReferenceRepositoryImpl[models.User]{DB: db.DB},
	}
}
