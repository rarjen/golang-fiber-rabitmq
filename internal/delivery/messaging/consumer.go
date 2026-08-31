package messaging

import (
	"context"
	"encoding/json"
	"golang-clean-architecture/internal/model"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type ConsumerHandler[T model.Event] func(event T) error

type Consumer[T model.Event] struct {
	Channel *amqp.Channel
	Queue   string
	Log     *logrus.Logger
}

func (c *Consumer[T]) Listen(ctx context.Context, handler ConsumerHandler[T]) {
	// 1. Declare Queue secara otomatis agar tidak error 404
	q, err := c.Channel.QueueDeclare(
		c.Queue,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		c.Log.Fatalf("Failed to declare queue '%s': %v", c.Queue, err)
	}

	// 2. Register Consumer
	msgs, err := c.Channel.ConsumeWithContext(
		ctx,
		q.Name,
		"",
		false, // auto-ack = false (manual ack untuk reliability)
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		c.Log.Fatalf("Failed to register consumer for queue '%s': %v", c.Queue, err)
	}

	c.Log.Infof("Consumer is listening on queue: %s", c.Queue)

	for {
		select {
		case <-ctx.Done():
			c.Log.Infof("Consumer for queue '%s' stopped", c.Queue)
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}

			var event T
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				c.Log.WithError(err).Error("Failed to unmarshal message payload")
				_ = msg.Nack(false, false) // buang pesan jika format data corrupt
				continue
			}

			// Eksekusi logic handler
			if err := handler(event); err != nil {
				c.Log.WithError(err).Error("Failed to process event")
				_ = msg.Nack(false, true) // requeue pesan jika terjadi error proses
			} else {
				_ = msg.Ack(false)
			}
		}
	}
}
