package kafka

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com.br/devfullcycle/fc-desafio-eda-balances/pkg/events"
	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type KafkaConsumer struct {
	consumer *ckafka.Consumer
	eventHandler events.EventHandler
}

func NewKafkaConsumer(configMap *ckafka.ConfigMap, topics []string, handler events.EventHandler) *KafkaConsumer {
	ckafkaConsumer, err := ckafka.NewConsumer(configMap)
	if err != nil {
		fmt.Println(err)
	}
	ckafkaConsumer.SubscribeTopics(topics, nil)

	return &KafkaConsumer{
		consumer: ckafkaConsumer,
		eventHandler: handler,
	}
}

func (c *KafkaConsumer) Listen() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	keepRunning := true

	for keepRunning {
		select {
		case sig := <-sigChan:
			fmt.Printf("System signal caught: %v. Initiating shutdown...\n", sig)
			keepRunning = false

		default:
			// Poll for a single event/message with a 100ms timeout
			ev := c.consumer.Poll(100)
			if ev == nil {
				continue
			}

			// Evaluate what type of event was received
			switch e := ev.(type) {
			case *ckafka.Message:
				// Process the Kafka record payload
				c.processMessage(e)

			case ckafka.Error:
				// Handle non-fatal background broker errors
				fmt.Printf("Kafka communication error: %v (Code: %v)\n", e, e.Code())
				if e.IsFatal() {
					fmt.Println("Fatal client error encountered. Terminating execution.")
					keepRunning = false
				}

			default:
				// Ignored events like partition rebalances or offset commits
				// Can be logged for debugging if necessary
			}
		}
	}
	fmt.Println("Listener terminated safely.")
}

func (c *KafkaConsumer) processMessage(msg *ckafka.Message) {
	err := c.eventHandler.Handle(string(msg.Value))
	if (err != nil) {
		fmt.Printf("Error processing message: %v \n", err)
	}
}
