package messaging

import (
	"context"
	"encoding/json"
	"golang-clean-architecture/internal/model"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type Producer[T model.Event] struct {
	Channel *amqp.Channel
	Route   string
	Log     *logrus.Logger
}

func (p *Producer[T]) Send(event T) error {
	payload, err := json.Marshal(event)
	if err != nil {
		p.Log.WithError(err).Error("Failed to marshal payload")
		return err
	}

	err = p.Channel.PublishWithContext(
		context.Background(),
		"",      // exchange
		p.Route, // routing key / queue name
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         payload,
		},
	)
	if err != nil {
		p.Log.WithError(err).Error("Failed to publish message to RabbitMQ")
		return err
	}

	p.Log.Infof("Published event to RabbitMQ: %s", p.Route)
	return nil
}
