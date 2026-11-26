package models

type Quiz struct {
	ID         string
	Title      string
	QuizDate   string
	Status     string
	TeamsCount int32
	Rounds     []*Round
}

type Round struct {
	ID        string
	QuizID    string
	Title     string
	RoundNum  int32
	Status    string
	Questions []*Question
}

type Question struct {
	ID            string
	RoundID       string
	Text          string
	CorrectAnswer string
	Points        int32
	CorrectRate   float64
}

type QuestionCache struct {
	QuestionID    string `json:"question_id"`
	RoundID       string `json:"round_id"`
	QuizID        string `json:"quiz_id"`
	CorrectAnswer string `json:"correct_answer"`
	Points        int32  `json:"points"`
	RoundStatus   string `json:"round_status"`
	QuizStatus    string `json:"quiz_status"`
}

type OutboxEvent struct {
	ID        string
	EventType string
	Payload   string
	Status    string
}