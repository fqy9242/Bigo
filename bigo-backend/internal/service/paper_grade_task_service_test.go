package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/tmc/langchaingo/llms"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/repository"
)

type mobileTaskGradeModel struct {
	started chan struct{}
	release chan struct{}
}

func (m *mobileTaskGradeModel) GenerateContent(ctx context.Context, _ []llms.MessageContent, _ ...llms.CallOption) (*llms.ContentResponse, error) {
	close(m.started)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-m.release:
		return &llms.ContentResponse{Choices: []*llms.ContentChoice{{Content: `{"summary":"完成","items":[{"questionId":1,"recognizedAnswer":"D","score":10,"correct":true,"confidence":95}]}`}}}, nil
	}
}

func (m *mobileTaskGradeModel) Call(context.Context, string, ...llms.CallOption) (string, error) {
	return "", errors.New("unused")
}

func TestPaperGradeTaskSurvivesMobileHTTPDisconnect(t *testing.T) {
	modelStub := &mobileTaskGradeModel{started: make(chan struct{}), release: make(chan struct{})}
	ai := &AiService{multimodalLLM: modelStub, multimodalModel: "test"}
	queue := make(chan model.PaperGradeTask, 1)
	finished := make(chan error, 1)
	failed := make(chan string, 1)
	worker := &PaperGradeTaskService{wake: make(chan struct{}, 1), timeout: time.Second,
		claim: func() (*model.PaperGradeTask, error) {
			select {
			case task := <-queue:
				return &task, nil
			default:
				return nil, nil
			}
		},
		process: func(ctx context.Context, _ model.PaperGradeTask) error {
			_, err := ai.GradePaperImages(ctx, []aiPaperQuestion{{ID: 1, Type: "single", ReferenceAnswer: "D. 4", MaxScore: 10}},
				[]aiImportFilePart{{DataURL: "data:image/jpeg;base64,dGVzdA=="}}, nil)
			finished <- err
			return err
		}, fail: func(_ int64, message string) { failed <- message },
	}
	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker()
	workerDone := make(chan struct{})
	go func() { worker.run(workerCtx); close(workerDone) }()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Once enqueued, the job belongs to the worker, not this HTTP request.
		queue <- model.PaperGradeTask{ID: 1, Status: gradeTaskQueued, ImagesJSON: "saved"}
		worker.notify()
		<-r.Context().Done()
	}))
	defer server.Close()
	requestCtx, disconnect := context.WithCancel(context.Background())
	defer disconnect()
	request, _ := http.NewRequestWithContext(requestCtx, http.MethodPost, server.URL, nil)
	clientDone := make(chan error, 1)
	go func() {
		response, err := server.Client().Do(request)
		if response != nil {
			response.Body.Close()
		}
		clientDone <- err
	}()
	select {
	case <-modelStub.started:
	case <-time.After(time.Second):
		t.Fatal("worker did not reach real AI entry point")
	}
	disconnect()
	if err := <-clientDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected mobile HTTP disconnection, got %v", err)
	}
	select {
	case err := <-finished:
		t.Fatalf("client disconnect canceled worker: %v", err)
	default:
	}
	close(modelStub.release)
	select {
	case err := <-finished:
		if err != nil {
			t.Fatalf("background grading failed: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("background grading did not complete")
	}
	stopWorker()
	select {
	case <-workerDone:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
	select {
	case message := <-failed:
		t.Fatalf("successful task was marked failed: %s", message)
	default:
	}
}

func TestPaperGradeTaskFailureRetainsImagesAndHasBoundedLifetime(t *testing.T) {
	manifest, err := marshalPaperGradeTaskImages([]model.PaperGradeImage{{UserID: 3, PageIndex: 1, ObjectKey: "private/page.jpg", ContentType: "image/jpeg"}})
	if err != nil {
		t.Fatal(err)
	}
	task := model.PaperGradeTask{ID: 1, UserID: 3, Status: gradeTaskRunning, ImagesJSON: string(manifest)}
	var failure string
	worker := &PaperGradeTaskService{timeout: 5 * time.Millisecond,
		process: func(ctx context.Context, _ model.PaperGradeTask) error { <-ctx.Done(); return ctx.Err() },
		fail: func(id int64, message string) {
			if id != task.ID {
				t.Fatal("wrong failure target")
			}
			failure = message
		},
	}
	worker.runTask(task)
	if failure == "" {
		t.Fatal("failure must be recorded")
	}
	images, err := paperGradeTaskImages(task)
	if err != nil || len(images) != 1 || images[0].ObjectKey != "private/page.jpg" {
		t.Fatalf("failure discarded original images: %#v %v", images, err)
	}
	vo, _ := json.Marshal(paperGradeTaskVO(task, model.PaperExam{ID: 42}, true))
	if strings.Contains(string(vo), "private/page.jpg") || strings.Contains(string(vo), "objectKey") {
		t.Fatalf("API leaked private object metadata: %s", vo)
	}
	task.UserID = 4
	if _, err := paperGradeTaskImages(task); err == nil {
		t.Fatal("cross-user images must be rejected")
	}
}

func newTaskTestDB(t *testing.T) sqlmock.Sqlmock {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDB, SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	previous := repository.DB
	repository.DB = db
	t.Cleanup(func() { repository.DB = previous; sqlDB.Close() })
	return mock
}

func TestPaperGradeTaskClaimIsConditional(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM `paper_grade_task`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "paper_id", "status"}).AddRow(1, 3, 42, gradeTaskQueued))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `paper_grade_task`").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	task, err := (&PaperGradeTaskService{}).claimNext()
	if err != nil || task != nil {
		t.Fatalf("lost claim must not execute or charge AI: %#v %v", task, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPaperGradeTaskResultAndSuccessAreAtomic(t *testing.T) {
	for _, rows := range []int64{1, 0} {
		t.Run(map[int64]string{1: "commit", 0: "rollback"}[rows], func(t *testing.T) {
			mock := newTaskTestDB(t)
			previousAI := DefaultAiService
			DefaultAiService = &AiService{multimodalLLM: &flakyPaperGradeModel{responseRaw: `{"summary":"完成","items":[{"questionId":1,"recognizedAnswer":"D","score":0,"correct":false,"confidence":95}]}`}, multimodalModel: "test"}
			t.Cleanup(func() { DefaultAiService = previousAI })
			mock.ExpectBegin()
			mock.ExpectExec("INSERT INTO `paper_grade`").WillReturnResult(sqlmock.NewResult(9, 1))
			mock.ExpectExec("INSERT INTO `paper_grade_image`").WillReturnResult(sqlmock.NewResult(10, 1))
			mock.ExpectExec("UPDATE `paper_grade`").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("UPDATE `paper_grade_task`").WillReturnResult(sqlmock.NewResult(0, rows))
			if rows == 1 {
				mock.ExpectCommit()
			} else {
				mock.ExpectRollback()
			}
			taskID := int64(1)
			paper := model.PaperExam{ID: 42, QuestionsJSON: `[{"id":1,"type":"single","answer":"D. 4"}]`}
			result, err := gradePreparedPaperImagesWithOptions(context.Background(), 3, 0, paper, nil, "test", "test", []aiImportFilePart{{DataURL: "data:test"}}, nil, nil, time.Now(), time.Now(),
				paperGradePersistenceOptions{TaskID: &taskID, Images: []model.PaperGradeImage{{UserID: 3, PageIndex: 1, ObjectKey: "private/page.jpg"}}})
			if rows == 1 {
				if err != nil || result == nil || result.EarnedScore != 100 || !result.Items[0].Correct {
					t.Fatalf("bad committed result: %#v %v", result, err)
				}
			} else if err == nil || result != nil {
				t.Fatalf("lost task claim must roll back grade: %#v %v", result, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func taskRows(status string) *sqlmock.Rows {
	manifest, _ := marshalPaperGradeTaskImages([]model.PaperGradeImage{{UserID: 3, PageIndex: 1, ObjectKey: "private/page.jpg"}})
	return sqlmock.NewRows([]string{"id", "user_id", "paper_id", "request_key", "status", "images_json"}).AddRow(1, 3, 42, "same-upload", status, string(manifest))
}

func taskPaperRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "user_id", "source_type", "title"}).AddRow(42, 3, paperSourceWrongBook, "test")
}

func TestPaperGradeTaskSubmissionKeyIsIdempotent(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM `paper_grade_task`").WithArgs(int64(3), "same-upload", 1).WillReturnRows(taskRows(gradeTaskQueued))
	mock.ExpectQuery("SELECT .*FROM `paper_grade_task`").WithArgs(int64(1), int64(3), 1).WillReturnRows(taskRows(gradeTaskQueued))
	mock.ExpectQuery("SELECT .*FROM `paper_exam`").WithArgs(int64(42), int64(3), 1).WillReturnRows(taskPaperRows())
	task, err := (&PaperGradeTaskService{}).existing(3, 42, "same-upload")
	if err != nil || task == nil || task.ID != 1 || task.Status != gradeTaskQueued {
		t.Fatalf("repeated upload key must return the saved task: %#v %v", task, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPaperGradeTaskRetryDoesNotDuplicateRunningWork(t *testing.T) {
	for _, state := range []string{gradeTaskRunning, gradeTaskFailed} {
		t.Run(state, func(t *testing.T) {
			mock := newTaskTestDB(t)
			mock.ExpectQuery("SELECT .*FROM `paper_grade_task`").WillReturnRows(taskRows(state))
			mock.ExpectQuery("SELECT .*FROM `paper_exam`").WillReturnRows(taskPaperRows())
			mock.ExpectBegin()
			mock.ExpectQuery("SELECT .*FROM `paper_exam`.*FOR UPDATE").WillReturnRows(taskPaperRows())
			mock.ExpectQuery("SELECT .*FROM `paper_grade_task`.*FOR UPDATE").WillReturnRows(taskRows(state))
			wantStatus := state
			if state == gradeTaskFailed {
				mock.ExpectQuery("SELECT count.*FROM `paper_grade_task`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectExec("UPDATE `paper_grade_task`.*retry_count.*retry_count \\+ 1").WillReturnResult(sqlmock.NewResult(0, 1))
				wantStatus = gradeTaskQueued
			}
			mock.ExpectCommit()
			mock.ExpectQuery("SELECT .*FROM `paper_grade_task`").WillReturnRows(taskRows(wantStatus))
			mock.ExpectQuery("SELECT .*FROM `paper_exam`").WillReturnRows(taskPaperRows())
			task, err := (&PaperGradeTaskService{}).Retry(3, 1, true)
			if err != nil || task == nil || task.ID != 1 || task.Status != wantStatus {
				t.Fatalf("retry must reuse a saved failed task, not duplicate running work: %#v %v", task, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPaperGradeTaskRecordsAreUserScoped(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM `paper_grade_task`").WithArgs(int64(1), int64(4), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}))
	if task, err := (&PaperGradeTaskService{}).Detail(4, 1); task != nil || err == nil {
		t.Fatal("another user's task must not be accessible")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
