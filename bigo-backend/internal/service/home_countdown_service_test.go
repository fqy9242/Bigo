package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"bigo-backend-go/internal/model/dto"
)

func countdownEnabled(value bool) *bool { return &value }

func TestHomeCountdownValidation(t *testing.T) {
	request := dto.SaveHomeCountdownRequest{Enabled: countdownEnabled(true), Title: " 2027考研 ", TargetDate: "2028-02-29", Quotes: []string{" 稳步向前 ", "", "稳步向前"}}
	item, err := buildHomeCountdown(3, request)
	if err != nil || item.UserID != 3 || item.Title != "2027考研" || item.TargetDate != "2028-02-29" || item.QuotesJSON != `["稳步向前"]` {
		t.Fatalf("valid calendar configuration was changed: %+v %v", item, err)
	}
	for _, mutate := range []func(*dto.SaveHomeCountdownRequest){
		func(r *dto.SaveHomeCountdownRequest) { r.Enabled = nil },
		func(r *dto.SaveHomeCountdownRequest) { r.Title = "" },
		func(r *dto.SaveHomeCountdownRequest) { r.Title = strings.Repeat("字", 61) },
		func(r *dto.SaveHomeCountdownRequest) { r.TargetDate = "2027-02-29" },
		func(r *dto.SaveHomeCountdownRequest) { r.TargetDate = "2028-02-30" },
		func(r *dto.SaveHomeCountdownRequest) { r.TargetDate = "0001-01-01" },
		func(r *dto.SaveHomeCountdownRequest) { r.TargetDate = "" },
		func(r *dto.SaveHomeCountdownRequest) { r.Quotes = make([]string, 13) },
		func(r *dto.SaveHomeCountdownRequest) { r.Quotes = []string{strings.Repeat("字", 161)} },
	} {
		next := request
		mutate(&next)
		if _, err := buildHomeCountdown(3, next); err == nil {
			t.Fatalf("invalid configuration accepted: %+v", next)
		}
	}
	if _, err := buildHomeCountdown(0, request); err == nil {
		t.Fatal("anonymous configuration accepted")
	}
	request.Enabled = countdownEnabled(false)
	request.TargetDate = ""
	request.Title = ""
	if _, err := buildHomeCountdown(3, request); err != nil {
		t.Fatal("hiding a new countdown must not require a date", err)
	}
}

func TestHomeCountdownGetDoesNotCreateFakeGoal(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM `user_home_countdown`").WithArgs(int64(3), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	result, err := DefaultHomeCountdownService.Get(3)
	if err != nil || result.Configured || result.Enabled || result.TargetDate != "" || result.TimeZone != "Asia/Shanghai" || result.Quotes == nil {
		t.Fatalf("new user must configure their own date: %+v %v", result, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestHomeCountdownUserScopeAndUpsert(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `user_home_countdown`.*ON DUPLICATE KEY UPDATE").WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), nil, int64(3), true, "考研", "2027-12-25", `["稳步向前"]`).WillReturnResult(sqlmock.NewResult(7, 1))
	mock.ExpectCommit()
	result, err := DefaultHomeCountdownService.Save(3, dto.SaveHomeCountdownRequest{Enabled: countdownEnabled(true), Title: "考研", TargetDate: "2027-12-25", Quotes: []string{"稳步向前"}})
	if err != nil || !result.Configured || !result.Enabled || result.TargetDate != "2027-12-25" {
		t.Fatalf("upsert failed: %+v %v", result, err)
	}
	mock.ExpectQuery("SELECT .*FROM `user_home_countdown`").WithArgs(int64(4), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "enabled", "title", "target_date", "quotes_json"}).AddRow(9, 4, false, "另一个目标", "2028-01-01", "[]"))
	other, err := DefaultHomeCountdownService.Get(4)
	if err != nil || other.Title != "另一个目标" || other.Enabled {
		t.Fatalf("configuration crossed user boundaries: %+v %v", other, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestHomeCountdownResetOnlyDeletesCurrentUserSetting(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM `user_home_countdown` WHERE user_id = \\?").WithArgs(int64(3)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	result, err := DefaultHomeCountdownService.Reset(3)
	if err != nil || result.Configured || result.Enabled {
		t.Fatalf("reset failed: %+v %v", result, err)
	}
	data, _ := json.Marshal(result)
	if !strings.Contains(string(data), `"quotes":[]`) {
		t.Fatal("empty quotes must remain a list")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
