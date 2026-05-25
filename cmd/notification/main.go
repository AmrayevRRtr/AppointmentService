package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"QuickSlot/internal/notify"
	"QuickSlot/pkg/events"
	"QuickSlot/pkg/kafka"
)

func main() {
	brokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	topic := getEnv("KAFKA_TOPIC", events.TopicNotifications)
	groupID := getEnv("KAFKA_GROUP_ID", "notification-service")

	consumer := kafka.NewConsumer(brokers, topic, groupID)
	defer func() { _ = consumer.Close() }()

	sender := notify.LogSender{}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("notification service shutting down...")
		cancel()
	}()

	log.Printf("notification service started (brokers=%s topic=%s group=%s)", brokers, topic, groupID)

	for {
		msg, err := consumer.Fetch(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Println("notification service stopped")
				return
			}
			log.Printf("kafka fetch error: %v", err)
			continue
		}

		var event events.NotificationEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("invalid event payload: %v", err)
			_ = consumer.Commit(ctx, msg)
			continue
		}

		subject := notify.SubjectFor(event.Type)
		body := notify.BodyFor(event.Type, event.AppointmentID, event.SlotID)
		if err := sender.Send(ctx, event.UserEmail, subject, body); err != nil {
			log.Printf("send failed for appointment %d: %v", event.AppointmentID, err)
			continue
		}

		if err := consumer.Commit(ctx, msg); err != nil {
			log.Printf("commit failed: %v", err)
		}
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
