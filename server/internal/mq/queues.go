package mq

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

var Queues = []string{
	"summarise-tasks",
}

func InitQueues(ch *amqp.Channel) error {
	for _, q := range Queues {
		_, err := ch.QueueDeclare(
			q,     // queue name
			true,  // durable
			false, // auto-delete
			false, // exclusive
			false, // no-wait
			nil,   // args
		)
		if err != nil {
			log.Printf("Failed to declare queue %s: %v", q, err)
			return err
		}
	}
	return nil
}
