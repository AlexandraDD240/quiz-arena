package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"quiz-arena/match-service/internal/models"

	"github.com/segmentio/kafka-go"
)

type quizEventsStorage interface {
	MarkEventProcessed(ctx context.Context, evId string) (bool, error)
	GetLeaderboardFromDB(ctx context.Context, quizId string) ([]*models.LeaderItem, error)
}

type quizEvent struct {
	EventID   string `json:"event_id"`
	EventType string `json:"event_type"`
	QuizID    string `json:"quiz_id"`
	RoundID   string `json:"round_id"`
	RoundNum  int32  `json:"round_num"`
}

type QuizConsumer struct {
	reader  *kafka.Reader
	storage quizEventsStorage
	broker  string
	topic   string
}

func NewQuizConsumer(broker string, topic string, s quizEventsStorage) *QuizConsumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{broker},
		Topic:   topic,
		GroupID: "match-service-group"})
	return &QuizConsumer{
		reader:  r,
		storage: s,
		broker:  broker,
		topic:   topic}
}

func (c *QuizConsumer) Start(ctx context.Context) {
	ensureTopic(c.broker, c.topic)
	defer c.reader.Close()
	log.Printf("match consumer listening topic=%s", c.topic)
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
		var ev quizEvent
		if err := json.Unmarshal(msg.Value, &ev); err != nil {
			log.Printf("битый json из кафки: %v", err)
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}
		ok, err := c.storage.MarkEventProcessed(ctx, ev.EventID)
		if err != nil {
			log.Printf("ошибка проверки processed_events: %v", err)
			continue
		}
		if !ok {
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}
		switch ev.EventType {
		case "round_started":
			log.Printf("раунд %d начался (quiz=%s round=%s)", ev.RoundNum, ev.QuizID, ev.RoundID)
		case "round_finished":
			log.Printf("раунд %d завершен (quiz=%s round=%s)", ev.RoundNum, ev.QuizID, ev.RoundID)
		case "quiz_finished":
			lb, err := c.storage.GetLeaderboardFromDB(ctx, ev.QuizID)
			if err != nil {
				log.Printf("не удалось получить итоги квиза %s: %v", ev.QuizID, err)
			} else {
				log.Printf("квиз %s завершен, итогов команд: %d", ev.QuizID, len(lb))
				for _, item := range lb {
					log.Printf("место %d: %s — %d баллов", item.Place, item.TeamName, item.Score)
				}
			}
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("ошибка commit offset: %v", err)
		}
	}
}