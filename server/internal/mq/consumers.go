package mq

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"

	summary_consumer "github.com/PerrySmithMoss/digestify/internal/summary/consumer"
	"github.com/PerrySmithMoss/digestify/internal/summary/service"
)

type ConsumerDependencies struct {
	SummaryService *service.SummaryService
}

func StartAllConsumers(ch *amqp.Channel, deps ConsumerDependencies) error {
	consumers := []func(*amqp.Channel, ConsumerDependencies) error{
		startSummaryConsumer,
	}

	for _, start := range consumers {
		if err := start(ch, deps); err != nil {
			return err
		}
	}
	return nil
}

func startSummaryConsumer(ch *amqp.Channel, deps ConsumerDependencies) error {
	log.Println("Starting consumer: summarise-tasks")
	return summary_consumer.Start(ch, deps.SummaryService)
}
