package bootstrap

import (
	"quiz-arena/quiz-service/internal/api/quiz_service_api"
	"quiz-arena/quiz-service/internal/services/quizService"
)

func InitQuizServiceAPI(s *quizService.QuizService) *quiz_service_api.QuizServiceAPI {
	return quiz_service_api.NewQuizServiceAPI(s)
}