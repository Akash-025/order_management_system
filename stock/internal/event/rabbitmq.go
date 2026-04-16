package event

import (
	"log"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	conn *amqp.Connection
	url  string
	mu   sync.Mutex
}

var instance *Client
var once sync.Once

// ✅ Singleton connection
func GetClient(url string) *Client {
	once.Do(func() {
		instance = &Client{url: url}
		instance.connect()
	})
	return instance
}

func (c *Client) connect() {
	var err error

	for {
		c.conn, err = amqp.Dial(c.url)
		if err == nil {
			log.Println("✅ RabbitMQ connected")
			go c.reconnectHandler()
			return
		}

		log.Println("❌ RabbitMQ connection failed, retrying...")
		time.Sleep(5 * time.Second)
	}
}

// 🔁 Auto reconnect
func (c *Client) reconnectHandler() {
	errChan := make(chan *amqp.Error)
	c.conn.NotifyClose(errChan)

	err := <-errChan
	if err != nil {
		log.Println("⚠️ Connection closed, reconnecting...")
		c.connect()
	}
}

// ✅ Channel factory (important)
func (c *Client) CreateChannel() (*amqp.Channel, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.conn.Channel()
}

// func NewRabbitMQConnection(url string) (*amqp.Connection, *amqp.Channel, error) {
// 	conn, err := amqp.Dial(url)
// 	if err != nil {
// 		return nil, nil, err
// 	}

// 	ch, err := conn.Channel()
// 	if err != nil {
// 		return nil, nil, err
// 	}

// 	return conn, ch, nil
// }
