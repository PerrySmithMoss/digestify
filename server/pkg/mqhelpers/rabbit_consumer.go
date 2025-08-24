package mqhelpers

import (
	"github.com/rabbitmq/amqp091-go"
)

type RabbitConsumer struct {
	ch *amqp091.Channel
}

func NewRabbitConsumer(ch *amqp091.Channel) *RabbitConsumer {
	return &RabbitConsumer{ch: ch}
}

func (c *RabbitConsumer) Start(queue string, handler HandlerFunc) error {
	msgs, err := c.ch.Consume(queue, "", true, false, false, false, nil)
	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			if err := handler(msg.Body); err != nil {
				// TODO: log/metrics
			}
		}
	}()
	return nil
}
