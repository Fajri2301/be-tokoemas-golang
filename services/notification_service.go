package services

import (
	"context"
	"log"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
)

type NotificationService struct {
	app *firebase.App
}

func NewNotificationService(app *firebase.App) *NotificationService {
	return &NotificationService{app: app}
}

// SendPushNotification sends a Firebase Cloud Message
func (s *NotificationService) SendPushNotification(token, title, body, notifType string) error {
	if s.app == nil || token == "" {
		// Ignore if firebase app is not initialized or user has no FCM token
		return nil
	}

	client, err := s.app.Messaging(context.Background())
	if err != nil {
		log.Printf("Error getting Messaging client: %v\n", err)
		return err
	}

	message := &messaging.Message{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: map[string]string{
			"type": notifType,
		},
		Token: token,
	}

	response, err := client.Send(context.Background(), message)
	if err != nil {
		log.Printf("Error sending message: %v\n", err)
		return err
	}

	log.Printf("Successfully sent message: %v\n", response)
	return nil
}
