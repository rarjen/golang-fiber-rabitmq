package config

import (
	"fmt"
	"net/url"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// NewRabbitMQConnection membuat inisialisasi koneksi utama ke broker RabbitMQ
func NewRabbitMQConnection(viper *viper.Viper, log *logrus.Logger) *amqp.Connection {
	user := viper.GetString("rabbitmq.username")
	pass := viper.GetString("rabbitmq.password")
	host := viper.GetString("rabbitmq.host")
	port := viper.GetInt("rabbitmq.port")
	vhost := viper.GetString("rabbitmq.vhost")

	if vhost == "" {
		vhost = "/"
	}

	amqpURL := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		url.QueryEscape(user),
		url.QueryEscape(pass),
		host,
		port,
		url.PathEscape(vhost),
	)

	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	log.Info("Connected to RabbitMQ successfully")
	return conn
}

// NewRabbitMQChannel membuat channel AMQP dari koneksi aktif
func NewRabbitMQChannel(conn *amqp.Connection, log *logrus.Logger) *amqp.Channel {
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open RabbitMQ channel: %v", err)
	}

	log.Info("RabbitMQ channel opened successfully")
	return ch
}
