package models

type Team struct {
	ID         string
	QuizID     string
	Name       string
	TotalScore int32
}

type Submission struct {
	ID         string
	QuizID     string
	TeamID     string
	RoundID    string
	QuestionID string
	Answer     string
	IsCorrect  bool
	Points     int32
}

type LeaderItem struct {
	Place    int32
	TeamID   string
	TeamName string
	Score    int32
}

type OutboxEvent struct {
	ID        string
	EventType string
	Payload   string
	Status    string
}