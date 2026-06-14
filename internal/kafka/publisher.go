package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/IBM/sarama"
	"github.com/example/marketplace-integration-service/internal/domain"
)

type Publisher struct {
	producer         sarama.SyncProducer
	orderLinkedTopic string
	syncFailedTopic  string
}

func NewPublisher(producer sarama.SyncProducer, orderLinkedTopic, syncFailedTopic string) *Publisher {
	return &Publisher{producer: producer, orderLinkedTopic: orderLinkedTopic, syncFailedTopic: syncFailedTopic}
}

func NewSyncProducer(brokers []string, clientID string) (sarama.SyncProducer, error) {
	cfg := sarama.NewConfig()
	cfg.ClientID = clientID
	cfg.Producer.Return.Successes = true
	cfg.Producer.RequiredAcks = sarama.WaitForLocal
	cfg.Producer.Retry.Max = 3
	cfg.Version = sarama.V3_6_0_0
	return sarama.NewSyncProducer(brokers, cfg)
}

func (p *Publisher) OrderLinked(ctx context.Context, link domain.OrderLink) error {
	return p.publish(ctx, p.orderLinkedTopic, link.ExternalOrderID, link)
}

func (p *Publisher) SyncFailed(ctx context.Context, state domain.SyncState) error {
	return p.publish(ctx, p.syncFailedTopic, state.ExternalOrderID, state)
}

func (p *Publisher) Close() error {
	return p.producer.Close()
}

func (p *Publisher) publish(ctx context.Context, topic, key string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal kafka payload: %w", err)
	}
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(data),
	}
	done := make(chan error, 1)
	go func() {
		_, _, err := p.producer.SendMessage(msg)
		done <- err
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		if err != nil {
			return fmt.Errorf("send kafka message: %w", err)
		}
		return nil
	}
}
