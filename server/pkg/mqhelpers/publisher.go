package mqhelpers

import (
	"context"

	"github.com/rabbitmq/amqp091-go"
)

type Publisher interface {
	Publish(ctx context.Context, body []byte) error
}

type NoopPublisher struct{}

func (n *NoopPublisher) Publish(ctx context.Context, body []byte) error {
	return nil // does nothing
}

type RabbitPublisher struct {
	ch    *amqp091.Channel
	queue string
}

func NewRabbitPublisher(ch *amqp091.Channel, queue string) *RabbitPublisher {
	return &RabbitPublisher{ch: ch, queue: queue}
}

func (p *RabbitPublisher) Publish(ctx context.Context, body []byte) error {
	return p.ch.PublishWithContext(ctx,
		"",      // exchange
		p.queue, // routing key
		false,   // mandatory
		false,   // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
