package quizclient

import (
	"context"

	"quiz-arena/match-service/internal/pb/quiz_api"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type QuizClient struct {
	conn   *grpc.ClientConn
	client quiz_api.QuizServiceClient
}

func NewQuizClient(addr string) (*QuizClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к quiz-service")
	}
	return &QuizClient{
		conn:   conn,
		client: quiz_api.NewQuizServiceClient(conn)}, nil
}

func (c *QuizClient) CheckQuizExists(ctx context.Context, quizId string) (bool, string, error) {
	resp, err := c.client.CheckQuizExists(ctx, &quiz_api.CheckQuizExistsReq{
		QuizId: quizId})
	if err != nil {
		return false, "", errors.Wrap(err, "ошибка запроса CheckQuizExists")
	}
	return resp.Exists, resp.Status, nil
}

func (c *QuizClient) VerifyAnswer(ctx context.Context, quizId string, roundId string, qId string, ans string) (bool, int32, string, error) {
	resp, err := c.client.VerifyAnswer(ctx, &quiz_api.VerifyAnswerReq{
		QuizId:     quizId,
		RoundId:    roundId,
		QuestionId: qId,
		Answer:     ans})
	if err != nil {
		return false, 0, "", errors.Wrap(err, "ошибка запроса VerifyAnswer")
	}
	return resp.IsCorrect, resp.Points, resp.Msg, nil
}