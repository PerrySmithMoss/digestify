package consumer

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/PerrySmithMoss/digestify/internal/summary/service"
	"github.com/PerrySmithMoss/digestify/pkg/mqhelpers"
)

func Start(ch *amqp.Channel, svc *service.SummaryService) error {
	handler := func(body []byte) error {
		log.Println("Processing task...")
		return svc.ProcessTask(body)
	}

	return mqhelpers.StartConsumer(ch, "summarise-tasks", handler)
}
