package streaming

import (
	"context"
	"fmt"
	"log"

	"github.com/lumitransit/api/internal/config"
	"github.com/segmentio/kafka-go"
)

var Writer *kafka.Writer

func InitKafka(cfg *config.Config) {
	// Initialize a writer with Auto-Topic Creation enabled
	Writer = &kafka.Writer{
		Addr:                   kafka.TCP(cfg.KafkaBroker),
		Topic:                  "ride-events",
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true, // Tells Kafka to create "ride-events" if it's missing
		MaxAttempts:            5,    // Gives Kafka a few milliseconds to initialize the new topic
	}

	// Send a microscopic test message to verify the broker is listening
	err := Writer.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte("system-boot"),
			Value: []byte("Kafka Event Stream Initialized"),
		},
	)

	if err != nil {
		log.Printf("Failed to dial Kafka broker: %v", err)
		return
	}

	fmt.Println("✅ Successfully connected to Apache Kafka Stream!")
}