package services

import "chat-app-webrtc/repositories"

type MessageService interface {
}

type messageService struct {
	messageRepository repositories.MessageRepository
}

func ProvideMessageService(messageRepository repositories.MessageRepository) MessageService {
	return &messageService{
		messageRepository: messageRepository,
	}
}
