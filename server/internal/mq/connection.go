package mq

import (
	"log"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	conn     *amqp.Connection
	connErr  error
	initOnce sync.Once
)

func GetConnection(dsn string) (*amqp.Connection, error) {
	initOnce.Do(func() {
		conn, connErr = amqp.Dial(dsn)
		if connErr != nil {
			log.Printf("RabbitMQ connection error: %v", connErr)
		}
	})
	return conn, connErr
}
