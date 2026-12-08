package quizService

import (
	"context"
	"errors"
	"testing"

	"quiz-arena/quiz-service/internal/models"
)

type fakeStorage struct {
	quizzes   map[string]*models.Quiz
	rounds    map[string]*models.Round
	qVerify   *models.QuestionCache
	lastEv    *models.OutboxEvent
	errCreate error
	errGetQ   error
	errFinish error
	errAddR   error
	errGetR   error
	errUpdR   error
	errVerify error
}

func (f *fakeStorage) CreateQuiz(ctx context.Context, quiz *models.Quiz) error {
	if f.errCreate != nil {
		return f.errCreate
	}
	if f.quizzes == nil {
		f.quizzes = map[string]*models.Quiz{}
	}
	f.quizzes[quiz.ID] = quiz
	return nil
}

func (f *fakeStorage) GetQuizzes(ctx context.Context) ([]*models.Quiz, error) {
	if f.errGetQ != nil {
		return nil, f.errGetQ
	}
	var res []*models.Quiz
	for _, q := range f.quizzes {
		res = append(res, q)
	}
	return res, nil
}

func (f *fakeStorage) GetQuizByID(ctx context.Context, quizID string) (*models.Quiz, error) {
	if f.errGetQ != nil {
		return nil, f.errGetQ
	}
	return f.quizzes[quizID], nil
}

func (f *fakeStorage) FinishQuiz(ctx context.Context, quizID string, event *models.OutboxEvent) error {
	if f.errFinish != nil {
		return f.errFinish
	}
	if q, ok := f.quizzes[quizID]; ok {
		q.Status = "finished"
	}
	f.lastEv = event
	return nil
}

func (f *fakeStorage) AddRound(ctx context.Context, round *models.Round) error {
	if f.errAddR != nil {
		return f.errAddR
	}
	if f.rounds == nil {
		f.rounds = map[string]*models.Round{}
	}
	f.rounds[round.ID] = round
	return nil
}

func (f *fakeStorage) GetRoundByID(ctx context.Context, roundID string) (*models.Round, error) {
	if f.errGetR != nil {
		return nil, f.errGetR
	}
	return f.rounds[roundID], nil
}

func (f *fakeStorage) UpdateRoundStatus(ctx context.Context, roundID string, quizID string, status string, event *models.OutboxEvent) error {
	if f.errUpdR != nil {
		return f.errUpdR
	}
	if r, ok := f.rounds[roundID]; ok {
		r.Status = status
	}
	f.lastEv = event
	return nil
}

func (f *fakeStorage) GetQuestionForVerify(ctx context.Context, questionID string) (*models.QuestionCache, error) {
	if f.errVerify != nil {
		return nil, f.errVerify
	}
	return f.qVerify, nil
}

type fakeCache struct {
	qs       map[string]*models.QuestionCache
	statuses map[string]string
	errGet   error
	errSetSt error
}

func (c *fakeCache) SetQuestion(ctx context.Context, item *models.QuestionCache) error {
	if c.qs == nil {
		c.qs = map[string]*models.QuestionCache{}
	}
	c.qs[item.QuestionID] = item
	return nil
}

func (c *fakeCache) GetQuestion(ctx context.Context, questionID string) (*models.QuestionCache, error) {
	if c.errGet != nil {
		return nil, c.errGet
	}
	return c.qs[questionID], nil
}

func (c *fakeCache) SetRoundStatus(ctx context.Context, roundID string, status string) error {
	if c.errSetSt != nil {
		return c.errSetSt
	}
	if c.statuses == nil {
		c.statuses = map[string]string{}
	}
	c.statuses[roundID] = status
	return nil
}

func (c *fakeCache) GetRoundStatus(ctx context.Context, roundID string) (string, error) {
	return c.statuses[roundID], nil
}

func TestQuizCRUDAndCheck(t *testing.T) {
	st := &fakeStorage{}
	svc := NewQuizService(st, &fakeCache{})
	ctx := context.Background()

	q, err := svc.CreateQuiz(ctx, "  Зимний квиз  ", "2026-12-10")
	if err != nil || q.Title != "Зимний квиз" || q.Status != "draft" {
		t.Fatalf("ошибка создания квиза: %+v %v", q, err)
	}
	if _, err = svc.CreateQuiz(ctx, "   ", "2026-12-10"); err == nil {
		t.Fatalf("нужна ошибка на пустое название")
	}
	if _, err = svc.CreateQuiz(ctx, "Квиз", ""); err == nil {
		t.Fatalf("нужна ошибка на пустую дату")
	}
	st.errCreate = errors.New("db fail")
	if _, err = svc.CreateQuiz(ctx, "Квиз", "2026-12-10"); err == nil {
		t.Fatalf("нужна ошибка бд")
	}
	st.errCreate = nil

	list, err := svc.GetQuizzes(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("ошибка GetQuizzes: %d %v", len(list), err)
	}
	got, err := svc.GetQuizByID(ctx, q.ID)
	if err != nil || got.ID != q.ID {
		t.Fatalf("ошибка GetQuizByID: %v", err)
	}
	if _, err = svc.GetQuizByID(ctx, ""); err == nil {
		t.Fatalf("нужна ошибка на пустой id")
	}
	if _, err = svc.GetQuizByID(ctx, "none"); err == nil {
		t.Fatalf("нужна ошибка если квиз не найден")
	}

	ok, status, err := svc.CheckQuizExists(ctx, q.ID)
	if err != nil || !ok || status != "draft" {
		t.Fatalf("CheckQuizExists не сработал: %v %s %v", ok, status, err)
	}
	ok, _, err = svc.CheckQuizExists(ctx, "")
	if err != nil || ok {
		t.Fatalf("для пустого id должно быть false")
	}
	ok, _, err = svc.CheckQuizExists(ctx, "none")
	if err != nil || ok {
		t.Fatalf("для несуществующего id должно быть false")
	}

	st.errGetQ = errors.New("db err")
	if _, err = svc.GetQuizByID(ctx, q.ID); err == nil {
		t.Fatalf("нужна ошибка бд в GetQuizByID")
	}
	if _, _, err = svc.CheckQuizExists(ctx, q.ID); err == nil {
		t.Fatalf("нужна ошибка бд в CheckQuizExists")
	}
}

func TestFinishQuiz(t *testing.T) {
	st := &fakeStorage{
		quizzes: map[string]*models.Quiz{
			"q1": {ID: "q1", Title: "Финал", Status: "active"}}}
	svc := NewQuizService(st, &fakeCache{})
	ctx := context.Background()

	if _, _, err := svc.FinishQuiz(ctx, ""); err == nil {
		t.Fatalf("нужна ошибка на пустой id")
	}
	if _, _, err := svc.FinishQuiz(ctx, "none"); err == nil {
		t.Fatalf("нужна ошибка на несуществующий квиз")
	}
	st.errGetQ = errors.New("db err")
	if _, _, err := svc.FinishQuiz(ctx, "q1"); err == nil {
		t.Fatalf("нужна ошибка бд")
	}
	st.errGetQ = nil

	st.errFinish = errors.New("tx err")
	if _, _, err := svc.FinishQuiz(ctx, "q1"); err == nil {
		t.Fatalf("нужна ошибка FinishQuiz")
	}
	st.errFinish = nil

	id, status, err := svc.FinishQuiz(ctx, "q1")
	if err != nil || id != "q1" || status != "finished" || st.lastEv.EventType != "quiz_finished" {
		t.Fatalf("ошибка завершения квиза: %s %s %v", id, status, err)
	}
}

func TestAddRound(t *testing.T) {
	st := &fakeStorage{
		quizzes: map[string]*models.Quiz{
			"q1": {ID: "q1", Title: "Тест", Status: "draft"},
			"q2": {ID: "q2", Title: "Старый", Status: "finished"}}}
	svc := NewQuizService(st, &fakeCache{})
	ctx := context.Background()
	qs := []*models.Question{
		{Text: "2+2?", CorrectAnswer: "4", Points: 0}}

	if _, err := svc.AddRound(ctx, "", "Р1", 1, qs); err == nil {
		t.Fatalf("пустой quizId")
	}
	if _, err := svc.AddRound(ctx, "q1", " ", 1, qs); err == nil {
		t.Fatalf("пустое название")
	}
	if _, err := svc.AddRound(ctx, "q1", "Р1", 0, qs); err == nil {
		t.Fatalf("номер <= 0")
	}
	if _, err := svc.AddRound(ctx, "q1", "Р1", 1, nil); err == nil {
		t.Fatalf("нет вопросов")
	}
	if _, err := svc.AddRound(ctx, "none", "Р1", 1, qs); err == nil {
		t.Fatalf("квиз не найден")
	}
	if _, err := svc.AddRound(ctx, "q2", "Р1", 1, qs); err == nil {
		t.Fatalf("завершенный квиз")
	}
	if _, err := svc.AddRound(ctx, "q1", "Р1", 1, []*models.Question{{Text: "", CorrectAnswer: "1"}}); err == nil {
		t.Fatalf("пустой текст вопроса")
	}

	st.errGetQ = errors.New("db err")
	if _, err := svc.AddRound(ctx, "q1", "Р1", 1, qs); err == nil {
		t.Fatalf("ошибка чтения квиза")
	}
	st.errGetQ = nil

	st.errAddR = errors.New("insert err")
	if _, err := svc.AddRound(ctx, "q1", "Р1", 1, qs); err == nil {
		t.Fatalf("ошибка сохранения раунда")
	}
	st.errAddR = nil

	rId, err := svc.AddRound(ctx, "q1", "Раунд 1", 1, qs)
	if err != nil || rId == "" || st.rounds[rId].Questions[0].Points != 1 {
		t.Fatalf("ошибка добавления раунда: %s %v", rId, err)
	}
}

func TestUpdateRoundStatus(t *testing.T) {
	st := &fakeStorage{
		rounds: map[string]*models.Round{
			"r1": {ID: "r1", QuizID: "q1", RoundNum: 1, Status: "pending"}}}
	c := &fakeCache{}
	svc := NewQuizService(st, c)
	ctx := context.Background()

	if _, _, err := svc.UpdateRoundStatus(ctx, "", "active"); err == nil {
		t.Fatalf("пустой roundId")
	}
	if _, _, err := svc.UpdateRoundStatus(ctx, "r1", "broken"); err == nil {
		t.Fatalf("кривой статус")
	}
	if _, _, err := svc.UpdateRoundStatus(ctx, "none", "active"); err == nil {
		t.Fatalf("раунд не найден")
	}

	st.errGetR = errors.New("db err")
	if _, _, err := svc.UpdateRoundStatus(ctx, "r1", "active"); err == nil {
		t.Fatalf("ошибка чтения раунда")
	}
	st.errGetR = nil

	st.errUpdR = errors.New("upd err")
	if _, _, err := svc.UpdateRoundStatus(ctx, "r1", "active"); err == nil {
		t.Fatalf("ошибка обновления раунда")
	}
	st.errUpdR = nil

	id, status, err := svc.UpdateRoundStatus(ctx, "r1", "active")
	if err != nil || id != "r1" || status != "active" || st.lastEv.EventType != "round_started" || c.statuses["r1"] != "active" {
		t.Fatalf("ошибка активации раунда: %v", err)
	}

	c.errSetSt = errors.New("redis err")
	_, status, err = svc.UpdateRoundStatus(ctx, "r1", "finished")
	if err != nil || status != "finished" || st.lastEv.EventType != "round_finished" {
		t.Fatalf("ошибка завершения раунда: %v", err)
	}
}

func TestVerifyAnswer(t *testing.T) {
	st := &fakeStorage{
		qVerify: &models.QuestionCache{
			QuestionID:    "ques1",
			RoundID:       "r1",
			QuizID:        "q1",
			CorrectAnswer: "Париж",
			Points:        2,
			RoundStatus:   "active",
			QuizStatus:    "active"}}
	c := &fakeCache{errGet: errors.New("redis down")}
	svc := NewQuizService(st, c)
	ctx := context.Background()

	ok, pts, msg, err := svc.VerifyAnswer(ctx, "q1", "r1", "ques1", "  париж ")
	if err != nil || !ok || pts != 2 || msg != "верный ответ" {
		t.Fatalf("ответ должен засчитаться: %v %d %s %v", ok, pts, msg, err)
	}
	c.errGet = nil

	ok, pts, msg, err = svc.VerifyAnswer(ctx, "q1", "r1", "ques1", "Лондон")
	if err != nil || ok || pts != 0 || msg != "неверный ответ" {
		t.Fatalf("неверный ответ обработан криво: %v %d %s", ok, pts, msg)
	}
	ok, _, msg, err = svc.VerifyAnswer(ctx, "other", "r1", "ques1", "Париж")
	if err != nil || ok || msg != "вопрос не относится к этому квизу или раунду" {
		t.Fatalf("не сработала проверка quizId: %s", msg)
	}

	c.statuses = map[string]string{"r1": "finished"}
	ok, _, msg, err = svc.VerifyAnswer(ctx, "q1", "r1", "ques1", "Париж")
	if err != nil || ok || msg != "раунд сейчас не активен" {
		t.Fatalf("в закрытом раунде ответ не должен приниматься: %s", msg)
	}

	c.qs["ques1"].QuizStatus = "finished"
	ok, _, msg, err = svc.VerifyAnswer(ctx, "q1", "r1", "ques1", "Париж")
	if err != nil || ok || msg != "квиз уже завершен" {
		t.Fatalf("в завершенном квизе ответ не должен приниматься: %s", msg)
	}

	c.qs = map[string]*models.QuestionCache{}
	st.qVerify = nil
	ok, _, msg, err = svc.VerifyAnswer(ctx, "q1", "r1", "ques2", "Париж")
	if err != nil || ok || msg != "вопрос не найден" {
		t.Fatalf("должно вернуть вопрос не найден: %s", msg)
	}

	st.errVerify = errors.New("db err")
	if _, _, _, err = svc.VerifyAnswer(ctx, "q1", "r1", "ques2", "Париж"); err == nil {
		t.Fatalf("должна вернуться ошибка бд")
	}
}