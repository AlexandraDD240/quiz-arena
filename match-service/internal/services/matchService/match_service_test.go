package matchService

import (
	"context"
	"errors"
	"testing"

	"quiz-arena/match-service/internal/models"
)

type fakeMatchStorage struct {
	teams     map[string]*models.Team
	dupName   bool
	hasSub    bool
	lastSub   *models.Submission
	lastEv    *models.OutboxEvent
	dbLeaders []*models.LeaderItem
	errCreate error
	errGet    error
	errDup    error
	errHasSub error
	errSave   error
	errLB     error
}

func (f *fakeMatchStorage) CreateTeam(ctx context.Context, t *models.Team, ev *models.OutboxEvent) error {
	if f.errCreate != nil {
		return f.errCreate
	}
	if f.teams == nil {
		f.teams = map[string]*models.Team{}
	}
	f.teams[t.ID] = t
	f.lastEv = ev
	return nil
}

func (f *fakeMatchStorage) GetTeamsByQuizID(ctx context.Context, quizId string) ([]*models.Team, error) {
	if f.errGet != nil {
		return nil, f.errGet
	}
	var res []*models.Team
	for _, t := range f.teams {
		if t.QuizID == quizId {
			res = append(res, t)
		}
	}
	return res, nil
}

func (f *fakeMatchStorage) GetTeamByID(ctx context.Context, teamId string) (*models.Team, error) {
	if f.errGet != nil {
		return nil, f.errGet
	}
	return f.teams[teamId], nil
}

func (f *fakeMatchStorage) CheckTeamNameExists(ctx context.Context, quizId string, name string) (bool, error) {
	if f.errDup != nil {
		return false, f.errDup
	}
	return f.dupName, nil
}

func (f *fakeMatchStorage) HasSubmission(ctx context.Context, teamId string, qId string) (bool, error) {
	if f.errHasSub != nil {
		return false, f.errHasSub
	}
	return f.hasSub, nil
}

func (f *fakeMatchStorage) SaveSubmission(ctx context.Context, sub *models.Submission, ev *models.OutboxEvent) error {
	if f.errSave != nil {
		return f.errSave
	}
	f.lastSub = sub
	f.lastEv = ev
	return nil
}

func (f *fakeMatchStorage) GetLeaderboardFromDB(ctx context.Context, quizId string) ([]*models.LeaderItem, error) {
	if f.errLB != nil {
		return nil, f.errLB
	}
	return f.dbLeaders, nil
}

type fakeMatchCache struct {
	inited   bool
	addedPts int32
	lb       []*models.LeaderItem
	savedLB  bool
	errInit  error
	errAdd   error
	errGet   error
}

func (c *fakeMatchCache) InitTeamScore(ctx context.Context, quizId string, teamId string, teamName string) error {
	if c.errInit != nil {
		return c.errInit
	}
	c.inited = true
	return nil
}

func (c *fakeMatchCache) AddScore(ctx context.Context, quizId string, teamId string, pts int32) error {
	if c.errAdd != nil {
		return c.errAdd
	}
	c.addedPts += pts
	return nil
}

func (c *fakeMatchCache) GetLeaderboard(ctx context.Context, quizId string) ([]*models.LeaderItem, error) {
	if c.errGet != nil {
		return nil, c.errGet
	}
	return c.lb, nil
}

func (c *fakeMatchCache) SaveLeaderboard(ctx context.Context, quizId string, items []*models.LeaderItem) error {
	c.lb = items
	c.savedLB = true
	return nil
}

type fakeQuizClient struct {
	quizExists bool
	quizStatus string
	errCheck   error
	ansOk      bool
	ansPts     int32
	ansMsg     string
	errVerify  error
}

func (q *fakeQuizClient) CheckQuizExists(ctx context.Context, quizId string) (bool, string, error) {
	if q.errCheck != nil {
		return false, "", q.errCheck
	}
	return q.quizExists, q.quizStatus, nil
}

func (q *fakeQuizClient) VerifyAnswer(ctx context.Context, quizId string, roundId string, qId string, ans string) (bool, int32, string, error) {
	if q.errVerify != nil {
		return false, 0, "", q.errVerify
	}
	return q.ansOk, q.ansPts, q.ansMsg, nil
}

func TestRegisterAndGetTeams(t *testing.T) {
	st := &fakeMatchStorage{}
	c := &fakeMatchCache{}
	qc := &fakeQuizClient{quizExists: true, quizStatus: "draft"}
	svc := NewMatchService(st, c, qc)
	ctx := context.Background()

	if _, err := svc.RegisterTeam(ctx, "", "Знатоки"); err == nil {
		t.Fatalf("пустой quizId")
	}
	if _, err := svc.RegisterTeam(ctx, "q1", "   "); err == nil {
		t.Fatalf("пустое название")
	}
	qc.errCheck = errors.New("grpc err")
	if _, err := svc.RegisterTeam(ctx, "q1", "Знатоки"); err == nil {
		t.Fatalf("ошибка grpc")
	}
	qc.errCheck = nil

	qc.quizExists = false
	if _, err := svc.RegisterTeam(ctx, "q999", "Знатоки"); err == nil {
		t.Fatalf("квиз не найден")
	}
	qc.quizExists = true

	qc.quizStatus = "finished"
	if _, err := svc.RegisterTeam(ctx, "q1", "Знатоки"); err == nil {
		t.Fatalf("завершенный квиз")
	}
	qc.quizStatus = "draft"

	st.errDup = errors.New("db err")
	if _, err := svc.RegisterTeam(ctx, "q1", "Знатоки"); err == nil {
		t.Fatalf("ошибка проверки дубликата")
	}
	st.errDup = nil

	st.dupName = true
	if _, err := svc.RegisterTeam(ctx, "q1", "Знатоки"); err == nil {
		t.Fatalf("дубликат имени")
	}
	st.dupName = false

	st.errCreate = errors.New("create err")
	if _, err := svc.RegisterTeam(ctx, "q1", "Знатоки"); err == nil {
		t.Fatalf("ошибка сохранения команды")
	}
	st.errCreate = nil

	c.errInit = errors.New("redis err")
	team, err := svc.RegisterTeam(ctx, "q1", "  Знатоки  ")
	if err != nil || team.Name != "Знатоки" || st.lastEv.EventType != "team_registered" {
		t.Fatalf("ошибка регистрации: %+v %v", team, err)
	}
	c.errInit = nil
	if _, err = svc.RegisterTeam(ctx, "q1", "Бета"); err != nil || !c.inited {
		t.Fatalf("не инициализировался redis")
	}

	if _, err = svc.GetTeams(ctx, ""); err == nil {
		t.Fatalf("пустой quizId в GetTeams")
	}
	list, err := svc.GetTeams(ctx, "q1")
	if err != nil || len(list) != 2 {
		t.Fatalf("ошибка GetTeams: %d %v", len(list), err)
	}
}

func TestSubmitAnswer(t *testing.T) {
	st := &fakeMatchStorage{
		teams: map[string]*models.Team{
			"t1": {ID: "t1", QuizID: "q1", Name: "Альфа"}}}
	c := &fakeMatchCache{}
	qc := &fakeQuizClient{ansOk: true, ansPts: 3, ansMsg: "верный ответ"}
	svc := NewMatchService(st, c, qc)
	ctx := context.Background()

	if _, _, err := svc.SubmitAnswer(ctx, "", "t1", "r1", "q1", "Париж"); err == nil {
		t.Fatalf("пустые id")
	}
	if _, _, err := svc.SubmitAnswer(ctx, "q1", "t1", "r1", "q1", "  "); err == nil {
		t.Fatalf("пустой ответ")
	}
	st.errGet = errors.New("db err")
	if _, _, err := svc.SubmitAnswer(ctx, "q1", "t1", "r1", "q1", "Париж"); err == nil {
		t.Fatalf("ошибка чтения команды")
	}
	st.errGet = nil
	if _, _, err := svc.SubmitAnswer(ctx, "other", "t1", "r1", "q1", "Париж"); err == nil {
		t.Fatalf("команда из другого квиза")
	}

	st.errHasSub = errors.New("db err")
	if _, _, err := svc.SubmitAnswer(ctx, "q1", "t1", "r1", "ques1", "Париж"); err == nil {
		t.Fatalf("ошибка проверки дубля")
	}
	st.errHasSub = nil

	st.hasSub = true
	if _, _, err := svc.SubmitAnswer(ctx, "q1", "t1", "r1", "ques1", "Париж"); err == nil {
		t.Fatalf("повторный ответ")
	}
	st.hasSub = false

	qc.errVerify = errors.New("grpc err")
	if _, _, err := svc.SubmitAnswer(ctx, "q1", "t1", "r1", "ques1", "Париж"); err == nil {
		t.Fatalf("ошибка grpc verify")
	}
	qc.errVerify = nil

	qc.ansOk = false
	qc.ansPts = 0
	qc.ansMsg = "раунд сейчас не активен"
	if _, _, err := svc.SubmitAnswer(ctx, "q1", "t1", "r1", "ques1", "Париж"); err == nil {
		t.Fatalf("неактивный раунд")
	}

	qc.ansMsg = "неверный ответ"
	sub, msg, err := svc.SubmitAnswer(ctx, "q1", "t1", "r1", "ques1", "Лондон")
	if err != nil || sub.IsCorrect || sub.Points != 0 || msg != "неверный ответ" {
		t.Fatalf("неверный ответ должен сохраняться без ошибки: %+v %s %v", sub, msg, err)
	}

	qc.ansOk = true
	qc.ansPts = 3
	qc.ansMsg = "верный ответ"
	st.errSave = errors.New("save err")
	if _, _, err := svc.SubmitAnswer(ctx, "q1", "t1", "r1", "ques2", "Париж"); err == nil {
		t.Fatalf("ошибка сохранения ответа")
	}
	st.errSave = nil

	c.errAdd = errors.New("redis err")
	sub, msg, err = svc.SubmitAnswer(ctx, "q1", "t1", "r1", "ques2", "Париж")
	if err != nil || !sub.IsCorrect || sub.Points != 3 || msg != "верный ответ" {
		t.Fatalf("ответ не засчитан при сбое redis: %v", err)
	}
	c.errAdd = nil
	_, _, err = svc.SubmitAnswer(ctx, "q1", "t1", "r1", "ques3", "Париж")
	if err != nil || c.addedPts != 3 || st.lastEv.EventType != "answer_submitted" {
		t.Fatalf("баллы не добавились в redis")
	}
}

func TestGetLeaderboard(t *testing.T) {
	st := &fakeMatchStorage{
		dbLeaders: []*models.LeaderItem{
			{Place: 1, TeamID: "t1", TeamName: "Альфа", Score: 10}}}
	c := &fakeMatchCache{errGet: errors.New("redis down")}
	svc := NewMatchService(st, c, &fakeQuizClient{})
	ctx := context.Background()

	if _, err := svc.GetLeaderboard(ctx, " "); err == nil {
		t.Fatalf("пустой quizId")
	}
	st.errLB = errors.New("db err")
	if _, err := svc.GetLeaderboard(ctx, "q1"); err == nil {
		t.Fatalf("ошибка бд")
	}
	st.errLB = nil

	lb, err := svc.GetLeaderboard(ctx, "q1")
	if err != nil || len(lb) != 1 || lb[0].TeamName != "Альфа" || !c.savedLB {
		t.Fatalf("при сбое кэша лидерборд должен браться из бд: %v", err)
	}

	c.errGet = nil
	c.lb = []*models.LeaderItem{
		{Place: 1, TeamID: "t2", TeamName: "Бета", Score: 20}}
	lb, err = svc.GetLeaderboard(ctx, "q1")
	if err != nil || len(lb) != 1 || lb[0].TeamName != "Бета" {
		t.Fatalf("при живом кэше должен вернуться результат из redis")
	}
}