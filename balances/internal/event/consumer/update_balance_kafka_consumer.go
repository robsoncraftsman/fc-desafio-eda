package consumer

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type UpdateBalanceKafkaConsumer struct {
	consumer *ckafka.Consumer
}

func NewUpdateBalanceKafkaConsumer(configMap *ckafka.ConfigMap, topics []string) *UpdateBalanceKafkaConsumer {
	ckafkaConsumer, err := ckafka.NewConsumer(configMap)
	if err != nil {
		fmt.Println(err)
	}
	ckafkaConsumer.SubscribeTopics(topics, nil)

	return &UpdateBalanceKafkaConsumer{
		consumer: ckafkaConsumer,
	}
}

func (h *UpdateBalanceKafkaConsumer) Listen() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	keepRunning := true

	for keepRunning {
		select {
		case sig := <-sigChan:
			fmt.Printf("System signal caught: %v. Initiating shutdown...", sig)
			keepRunning = false

		default:
			// Poll for a single event/message with a 100ms timeout
			ev := h.consumer.Poll(100)
			if ev == nil {
				continue
			}

			// Evaluate what type of event was received
			switch e := ev.(type) {
			case *ckafka.Message:
				// Process the Kafka record payload
				h.processMessage(e)

			case ckafka.Error:
				// Handle non-fatal background broker errors
				fmt.Printf("Kafka communication error: %v (Code: %v)", e, e.Code())
				if e.IsFatal() {
					fmt.Printf("Fatal client error encountered. Terminating execution.")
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

func (h *UpdateBalanceKafkaConsumer) processMessage(msg *ckafka.Message) {
	fmt.Printf("\n [Message Received] \n"+
		"   Topic:     %s\n"+
		"   Partition: %d\n"+
		"   Offset:    %s\n"+
		"   Key:       %s\n"+
		"   Value:     %s\n"+
		"   Timestamp: %s\n",
		*msg.TopicPartition.Topic,
		msg.TopicPartition.Partition,
		msg.TopicPartition.Offset.String(),
		string(msg.Key),
		string(msg.Value),
		msg.Timestamp.Format(time.RFC3339),
	)
}
