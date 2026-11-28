package match_service_api

import (
	"context"
	"log"

	"quiz-arena/match-service/internal/pb/match_api"
)

func (a *MatchServiceAPI) RegisterTeam(ctx context.Context, req *match_api.RegisterTeamReq) (*match_api.RegisterTeamResp, error) {
	log.Printf("RegisterTeam: quiz_id=%s name=%s", req.QuizId, req.Name)
	t, err := a.service.RegisterTeam(ctx, req.QuizId, req.Name)
	if err != nil {
		return nil, err
	}
	return &match_api.RegisterTeamResp{
		TeamId: t.ID,
		Name:   t.Name}, nil
}

func (a *MatchServiceAPI) GetTeams(ctx context.Context, req *match_api.GetTeamsReq) (*match_api.GetTeamsResp, error) {
	list, err := a.service.GetTeams(ctx, req.QuizId)
	if err != nil {
		return nil, err
	}
	var res []*match_api.TeamInfo
	for _, t := range list {
		res = append(res, &match_api.TeamInfo{
			Id:         t.ID,
			QuizId:     t.QuizID,
			Name:       t.Name,
			TotalScore: t.TotalScore})
	}
	return &match_api.GetTeamsResp{Teams: res}, nil
}

func (a *MatchServiceAPI) SubmitAnswer(ctx context.Context, req *match_api.SubmitAnswerReq) (*match_api.SubmitAnswerResp, error) {
	log.Printf("SubmitAnswer: team=%s question=%s", req.TeamId, req.QuestionId)
	sub, msg, err := a.service.SubmitAnswer(ctx, req.QuizId, req.TeamId, req.RoundId, req.QuestionId, req.Answer)
	if err != nil {
		return nil, err
	}
	return &match_api.SubmitAnswerResp{
		SubmissionId: sub.ID,
		IsCorrect:    sub.IsCorrect,
		Points:       sub.Points,
		Msg:          msg}, nil
}

func (a *MatchServiceAPI) GetLeaderboard(ctx context.Context, req *match_api.GetLeaderboardReq) (*match_api.GetLeaderboardResp, error) {
	lb, err := a.service.GetLeaderboard(ctx, req.QuizId)
	if err != nil {
		return nil, err
	}
	var items []*match_api.LeaderItem
	for _, x := range lb {
		items = append(items, &match_api.LeaderItem{
			Place:    x.Place,
			TeamId:   x.TeamID,
			TeamName: x.TeamName,
			Score:    x.Score})
	}
	return &match_api.GetLeaderboardResp{
		QuizId: req.QuizId,
		Items:  items}, nil
}