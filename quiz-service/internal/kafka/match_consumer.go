package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type matchEventsStorage interface {
	HandleTeamRegistered(ctx context.Context, evId string, quizId string) error
	HandleAnswerSubmitted(ctx context.Context, evId string, qId string, isCorrect bool) error
}

type matchEvent struct {
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	QuizID     string `json:"quiz_id"`
	TeamID     string `json:"team_id"`
	QuestionID string `json:"question_id"`
	IsCorrect  bool   `json:"is_correct"`
}

type MatchConsumer struct {
	reader  *kafka.Reader
	storage matchEventsStorage
	broker  string
	topic   string
}

func NewMatchConsumer(broker string, topic string, s matchEventsStorage) *MatchConsumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{broker},
		Topic:   topic,
		GroupID: "quiz-service-group"})
	return &MatchConsumer{
		reader:  r,
		storage: s,
		broker:  broker,
		topic:   topic}
}

func (c *MatchConsumer) Start(ctx context.Context) {
	ensureTopic(c.broker, c.topic)
	defer c.reader.Close()
	log.Printf("quiz consumer listening topic=%s", c.topic)
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("ошибка чтения из %s: %v", c.topic, err)
			time.Sleep(2 * time.Second)
			continue
		}
		var ev matchEvent
		if err := json.Unmarshal(msg.Value, &ev); err != nil {
			log.Printf("битый json из кафки: %v", err)
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}
		switch ev.EventType {
		case "team_registered":
			err = c.storage.HandleTeamRegistered(ctx, ev.EventID, ev.QuizID)
		case "answer_submitted":
			err = c.storage.HandleAnswerSubmitted(ctx, ev.EventID, ev.QuestionID, ev.IsCorrect)
		default:
			err = nil
		}
		if err != nil {
			log.Printf("ошибка обработки события %s: %v", ev.EventType, err)
			continue
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("ошибка commit offset: %v", err)
		}
		log.Printf("обработано событие %s (id=%s)", ev.EventType, ev.EventID)
	}
}