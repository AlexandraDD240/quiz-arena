package kafka

import (
	"context"
	"log"
	"time"

	"quiz-arena/quiz-service/internal/models"

	"github.com/segmentio/kafka-go"
)

type outboxStorage interface {
	GetNewOutboxEvents(ctx context.Context, limit int) ([]*models.OutboxEvent, error)
	MarkOutboxSent(ctx context.Context, id string) error
}

type OutboxWorker struct {
	storage outboxStorage
	writer  *kafka.Writer
	broker  string
	topic   string
}

func NewOutboxWorker(broker string, topic string, s outboxStorage) *OutboxWorker {
	w := &kafka.Writer{
		Addr:                   kafka.TCP(broker),
		Topic:                  topic,
		AllowAutoTopicCreation: true}
	return &OutboxWorker{
		storage: s,
		writer:  w,
		broker:  broker,
		topic:   topic}
}

func ensureTopic(broker string, topic string) {
	conn, err := kafka.Dial("tcp", broker)
	if err != nil {
		log.Printf("kafka dial error: %v", err)
		return
	}
	defer conn.Close()
	_ = conn.CreateTopics(kafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     1,
		ReplicationFactor: 1})
}

func (w *OutboxWorker) Start(ctx context.Context) {
	ensureTopic(w.broker, w.topic)
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	log.Printf("quiz outbox worker started, topic=%s", w.topic)
	for {
		select {
		case <-ctx.Done():
			_ = w.writer.Close()
			return
		case <-t.C:
			w.sendBatch(ctx)
		}
	}
}

func (w *OutboxWorker) sendBatch(ctx context.Context) {
	list, err := w.storage.GetNewOutboxEvents(ctx, 20)
	if err != nil {
		log.Printf("ошибка получения outbox событий: %v", err)
		return
	}
	for _, ev := range list {
		err = w.writer.WriteMessages(ctx, kafka.Message{
			Key:   []byte(ev.ID),
			Value: []byte(ev.Payload)})
		if err != nil {
			log.Printf("ошибка отправки события %s в кафку: %v", ev.ID, err)
			continue
		}
		if err := w.storage.MarkOutboxSent(ctx, ev.ID); err != nil {
			log.Printf("ошибка обновления статуса outbox %s: %v", ev.ID, err)
			continue
		}
		log.Printf("отправлено в %s: %s (%s)", w.topic, ev.EventType, ev.ID)
	}
}