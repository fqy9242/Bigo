package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"net/http"
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/tmc/langchaingo/llms"
)

type unavailableBotAI struct {
	llms.Model
	calls int
}

func (m *unavailableBotAI) GenerateContent(context.Context, []llms.MessageContent, ...llms.CallOption) (*llms.ContentResponse, error) {
	m.calls++
	return nil, errors.New("API returned unexpected status code: 402: 余额不足 secret-test-only")
}

func TestBotImportRejectedIsNotSuccess(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM .wrong_book_ai_message.").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	provider := &unavailableBotAI{}
	old := DefaultAiService
	DefaultAiService = &AiService{multimodalLLM: provider, multimodalModel: "unit"}
	t.Cleanup(func() { DefaultAiService = old })
	var text string
	err := botRecord(context.Background(), 7, model.WrongBook{ID: 2, UserID: 7, Name: "高数"}, "求导", nil, func(msg string) error { text = msg; return nil })
	if err == nil {
		t.Fatal("rejected import was marked done after sending the error reply")
	}
	if provider.calls != 1 || !strings.Contains(text, "余额不足") || strings.Contains(text, "secret-test-only") || strings.Contains(text, "已保存") {
		t.Fatal("misleading diagnostic", text)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestBotImportPhotoOnlyOn402(t *testing.T) {
	for _, storageOK := range []bool{true, false} {
		name := "storage_error"
		if storageOK {
			name = "saved"
		}
		t.Run(name, func(t *testing.T) {
			mock := newTaskTestDB(t)
			oldAI, oldOSS, oldTransport := DefaultAiService, DefaultStorageService, http.DefaultTransport
			t.Cleanup(func() { DefaultAiService, DefaultStorageService, http.DefaultTransport = oldAI, oldOSS, oldTransport })
			provider := &unavailableBotAI{}
			DefaultAiService = &AiService{multimodalLLM: provider, multimodalModel: "fake"}
			InitStorageService(config.StorageConfig{OSS: config.OSSConfig{Bucket: "fixture", Endpoint: "oss.invalid", AccessKeyID: "unit", AccessKeySecret: "unit", UseSSL: true}})
			uploads := 0
			http.DefaultTransport = botTestTransport(func(req *http.Request) (*http.Response, error) {
				uploads++
				if req.Method != "PUT" || req.URL.Host != "fixture.oss.invalid" {
					t.Fatal("unexpected network request")
				}
				if !storageOK {
					return nil, errors.New("secret-test-only")
				}
				return botHTTP(""), nil
			})
			var buf bytes.Buffer
			if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 60, 30))); err != nil {
				t.Fatal(err)
			}
			part, err := botImagePart(buf.Bytes(), 0)
			if err != nil {
				t.Fatal(err)
			}
			mock.ExpectQuery("SELECT .*FROM .wrong_book_ai_message.").WillReturnRows(sqlmock.NewRows([]string{"id"}))
			if storageOK {
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT .*FROM .wrong_book. .*FOR UPDATE").WithArgs(6, 7, 1).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "reminder_enabled", "reminder_days_json"}).AddRow(6, 7, true, "[1,7,30]"))
				mock.ExpectQuery("SELECT .*FROM .wrong_book_item.").WithArgs(6).WillReturnRows(sqlmock.NewRows([]string{"id"}))
				mock.ExpectExec("INSERT INTO .wrong_book_ai_message.").WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectExec("INSERT INTO .wrong_book_item.").WillReturnResult(sqlmock.NewResult(87, 1))
				mock.ExpectExec("INSERT INTO .wrong_book_ai_message.").WillReturnResult(sqlmock.NewResult(2, 1))
				mock.ExpectCommit()
			}
			var reply string
			err = botRecord(context.Background(), 7, model.WrongBook{ID: 6, UserID: 7, Name: "高数"}, "", []aiImportFilePart{part, part}, func(msg string) error { reply = msg; return nil })
			state, _ := botState(10, err)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
			if provider.calls != 1 || uploads != 1 || strings.Contains(reply, "secret-test-only") {
				t.Fatal(provider.calls, uploads, reply)
			}
			if storageOK {
				if state != "photo_saved" || !strings.Contains(reply, "已存原图") || !strings.Contains(reply, "余额不足") || !strings.Contains(reply, "补识别 #87") || !strings.Contains(reply, "下次复习：") {
					t.Fatal(state, reply)
				}
			} else if state != "failed" || !strings.Contains(reply, "存储失败") || strings.Contains(reply, "已存原图") {
				t.Fatal(state, reply)
			}
		})
	}
}

func TestBotImportPhotoIdentityAndPaper(t *testing.T) {
	a, b := pendingPhotoDraft([]byte("first")), pendingPhotoDraft([]byte("second"))
	if a.Title == b.Title {
		t.Fatal("unrelated photos would merge")
	}
	yes := true
	item := model.WrongBookItem{ID: 57, SourceType: "ai", QuestionTitle: a.Title, QuestionType: a.Type, QuestionChapter: a.Chapter, ImageURLsJSON: `["https://fixture.example/q.png"]`, UseOriginalImage: &yes, ImageChoiceManual: true}
	if !isPendingPhoto(item) {
		t.Fatal("not retryable")
	}
	plan := planWrongBookAIImport([]dto.AIQuestionDraftVO{a, b, b}, []model.WrongBookItem{item})
	if len(plan.RefreshItems) != 1 || len(plan.NewQuestions) != 1 || plan.MergedCount != 1 {
		t.Fatal("wrong dedup plan")
	}
	paper := wrongBookPaperQuestions([]model.WrongBookItem{item})
	if len(paper) != 1 || paper[0].Title != "![](https://fixture.example/q.png)" || paper[0].Answer != "" {
		t.Fatal("wrong pending exam", paper)
	}
	item.Answer = "用户修订"
	if isPendingPhoto(item) {
		t.Fatal("would overwrite an edit")
	}
}

func TestBotImportStatusAndRedaction(t *testing.T) {
	for _, tc := range []struct{ message, want string }{
		{"HTTP 402: secret-test-only", "余额不足"}, {"HTTP 401: secret-test-only", "授权失败"},
		{"HTTP 429: secret-test-only", "过于频繁"}, {"context timeout: secret-test-only", "超时"},
		{"HTTP 503 secret-test-only", "503"}, {"parse error: secret-test-only", "暂时不可用"},
	} {
		msg := botOCRReason(errors.New(tc.message))
		if !strings.Contains(msg, tc.want) || strings.Contains(msg, "secret-test-only") {
			t.Fatal(msg)
		}
	}
	err := botFailure(func(string) error { return errWXExpired }, "无法下载题图")
	if !errors.Is(err, errWXExpired) {
		t.Fatal("lost expired binding")
	}
	if state, _ := botState(1, err); state != "failed" {
		t.Fatal(state)
	}
	if state, _ := botState(2, nil); state != "done" {
		t.Fatal(state)
	}
	if !strings.Contains(botOCRReason(context.DeadlineExceeded), "超时") {
		t.Fatal("missing deadline classification")
	}
}

func TestWeixinResumeDoesNotBlockStartupOrOtherBindings(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.MatchExpectationsInOrder(false)
	mock.ExpectQuery("SELECT .*FROM .weixin_bot_binding. WHERE active").WithArgs(true).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2))
	svc := &WeixinBotService{client: newWXClient(), workers: make(map[int64]context.CancelFunc)}
	svc.key = "unit-test"
	for _, id := range []int64{1, 2} {
		sealed, err := svc.seal(wxScope(id, "bot", "token"), "fixture")
		if err != nil {
			t.Fatal(err)
		}
		mock.ExpectQuery("SELECT b.*FROM weixin_bot_binding AS b JOIN user_account").WithArgs(id, true, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "bot_id", "base_url", "token_cipher"}).
				AddRow(id, id, "bot", wxBase, sealed))
		mock.ExpectQuery("SELECT .*FROM .study_bot_event.").WithArgs(wxApp, id, "pending", 1).
			WillReturnRows(sqlmock.NewRows([]string{"id"}))
	}
	polling := make(chan string, 2)
	svc.client.http.Transport = botTestTransport(func(req *http.Request) (*http.Response, error) {
		polling <- req.URL.Path
		<-req.Context().Done()
		return nil, req.Context().Err()
	})
	returned := make(chan struct{})
	go func() {
		svc.resume()
		close(returned)
	}()
	// Stop both workers before the shared test database is restored, even
	// if a regression starts the second one only after the first exits.
	t.Cleanup(func() {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			svc.mu.Lock()
			for _, stop := range svc.workers {
				stop()
			}
			idle := len(svc.workers) == 0
			svc.mu.Unlock()
			select {
			case <-returned:
				if idle {
					return
				}
			default:
			}
			time.Sleep(time.Millisecond)
		}
		t.Error("Weixin workers did not stop")
	})
	timeout := time.After(2 * time.Second)
	select {
	case <-returned:
	case <-timeout:
		t.Fatal("Weixin long polling blocked HTTP startup")
	}
	for i := 0; i < 2; i++ {
		select {
		case path := <-polling:
			if path != "/ilink/bot/getupdates" {
				t.Fatal(path)
			}
		case <-timeout:
			t.Fatal("not all active bindings started polling")
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
