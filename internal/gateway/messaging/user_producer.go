package messaging

import (
	"golang-clean-architecture/internal/model"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type UserProducer struct {
	Producer[*model.UserEvent]
}

func NewUserProducer(ch *amqp.Channel, log *logrus.Logger) *UserProducer {
	return &UserProducer{
		Producer: Producer[*model.UserEvent]{
			Channel: ch,
			Route:   "users",
			Log:     log,
		},
	}
}

// func (p *UserProducer) SendOTPMessage(ctx context.Context, email, otp string) error {
// 	payload, err := json.Marshal(map[string]string{
// 		"email": email,
// 		"otp":   otp,
// 	})
// 	if err != nil {
// 		p.Log.WithError(err).Error("Failed to marshal payload")
// 		return err
// 	}

// 	err = p.Channel.PublishWithContext(
// 		ctx,
// 		"",         // exchange
// 		"user_otp", // routing key / queue name
// 		false,
// 		false,
// 		amqp.Publishing{
// 			DeliveryMode: amqp.Persistent,
// 			ContentType:  "application/json",
// 			Body:         payload,
// 		},
// 	)
// 	if err != nil {
// 		p.Log.WithError(err).Error("Failed to publish message to RabbitMQ")
// 		return err
// 	}

// 	p.Log.Infof("Published OTP event for email: %s", email)
// 	return nil
// }
