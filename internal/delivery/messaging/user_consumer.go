package messaging

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type UserConsumer struct {
	Channel *amqp.Channel
	Log     *logrus.Logger
}

func NewUserConsumer(ch *amqp.Channel, log *logrus.Logger) *UserConsumer {
	return &UserConsumer{
		Channel: ch,
		Log:     log,
	}
}

func (c *UserConsumer) Listen(ctx context.Context) {
	msgs, err := c.Channel.ConsumeWithContext(
		ctx,
		"user_otp", // nama queue
		"",
		false, // auto ack = false
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		c.Log.Fatalf("Failed to register consumer: %v", err)
	}

	c.Log.Info("UserConsumer is listening on queue: user_otp")

	for {
		select {
		case <-ctx.Done():
			c.Log.Info("UserConsumer stopped")
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}

			var payload struct {
				Email string `json:"email"`
				OTP   string `json:"otp"`
			}

			if err := json.Unmarshal(msg.Body, &payload); err != nil {
				c.Log.WithError(err).Error("Failed to parse message")
				_ = msg.Nack(false, false)
				continue
			}

			// Proses pengiriman email Gmail / Third-party di sini
			c.Log.Infof("Sending OTP %s to %s via Gmail...", payload.OTP, payload.Email)

			_ = msg.Ack(false)
		}
	}
}
