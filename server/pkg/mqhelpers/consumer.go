package mqhelpers

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func StartConsumer(ch *amqp.Channel, queueName string, handler func([]byte) error) error {
	msgs, err := ch.Consume(
		queueName, "", true, false, false, false, nil,
	)
	if err != nil {
		return err
	}

	for msg := range msgs {
		go func(m amqp.Delivery) {
			if err := handler(m.Body); err != nil {
				log.Printf("Task failed: %v", err)
			}
		}(msg)
	}

	return nil
}
