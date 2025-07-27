package mq

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

func PublishSummarizeTask(ch *amqp.Channel, queueName string, payload []byte) error {
	_, err := ch.QueueDeclare(
		queueName, true, false, false, false, nil,
	)
	if err != nil {
		return err
	}
	return ch.Publish(
		"", queueName, false, false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        payload,
		},
	)
}
