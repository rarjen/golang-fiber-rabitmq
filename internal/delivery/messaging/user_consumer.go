package messaging

import (
	"context"
	"golang-clean-architecture/internal/model"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type UserConsumer struct {
	Consumer[*model.UserEvent]
}

func NewUserConsumer(ch *amqp.Channel, log *logrus.Logger) *UserConsumer {
	return &UserConsumer{
		Consumer: Consumer[*model.UserEvent]{
			Channel: ch,
			Queue:   "users",
			Log:     log,
		},
	}
}

// HandleEvent berisi logika pemrosesan event
func (u *UserConsumer) HandleEvent(event *model.UserEvent) error {
	u.Log.Infof("Processing User Event: %+v", event)
	return nil
}

func (u *UserConsumer) Start(ctx context.Context) {
	u.Listen(ctx, u.HandleEvent)
}

// HandleProcessOTP menangani eksekusi pengiriman OTP
// func (u *UserConsumer) HandleProcessOTP(event *model.UserEvent) error {
// 	u.Log.Infof("Processing User Event -> ID: %s, Action: %s", event.GetId(), event.GetAction())

// 	// Masukkan logika kirim OTP / Email / logic lainnya di sini
// 	return nil
// }

// // Start menjalankan listener dengan handler yang ditentukan
// func (u *UserConsumer) Start(ctx context.Context) {
// 	u.Listen(ctx, u.HandleProcessOTP)
// }
