package service

import (
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/pkg/utils"
	"database/sql/driver"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"strings"
	"testing"
	"time"
)

type captureRecoveryHash struct{ value *string }

func (m captureRecoveryHash) Match(value driver.Value) bool {
	v, ok := value.(string)
	if ok {
		*m.value = v
	}
	return ok && strings.HasPrefix(v, "$2")
}

func TestRecoveryRequestStoresOnlyHashAndDoesNotEnumerateUsers(t *testing.T) {
	message := ""
	for _, exists := range []bool{true, false} {
		mock := newTaskTestDB(t)
		rows := sqlmock.NewRows([]string{"id", "account"})
		if exists {
			rows.AddRow(3, "student@example.com")
		}
		mock.ExpectQuery("SELECT .*FROM `user_account`").WithArgs("student@example.com", 1).WillReturnRows(rows)
		storedHash := ""
		var sent []recoveryEmail
		service := &AuthRecoveryService{enabled: func() bool { return true }, send: func(mail recoveryEmail) error { sent = append(sent, mail); return nil }}
		if exists {
			mock.ExpectBegin()
			mock.ExpectExec("UPDATE `auth_recovery_challenge`").WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectExec("INSERT INTO `auth_recovery_challenge`").WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), nil, sqlmock.AnyArg(), int64(3), recoveryReset, "student@example.com", captureRecoveryHash{&storedHash}, 0, sqlmock.AnyArg(), nil).WillReturnResult(sqlmock.NewResult(9, 1))
			mock.ExpectCommit()
		}
		result, err := service.Request(0, dto.RecoveryCodeRequest{Account: "student@example.com"}, "fixture-ip")
		if err != nil || len(result.ChallengeID) != 32 || result.ExpiresIn != 600 {
			t.Fatalf("%+v %v", result, err)
		}
		if message != "" && message != result.Message {
			t.Fatal("account enumeration through response")
		}
		message = result.Message
		if exists {
			if len(sent) != 1 || !validRecoveryCode(sent[0].Code) || !utils.PasswordVerify(sent[0].Code, storedHash) {
				t.Fatal("mail code and stored hash differ")
			}
		} else if len(sent) != 0 {
			t.Fatal("unknown user received mail")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
}
func recoveryChallengeRows(hash string, now time.Time, attempts int, consumed interface{}, expires time.Time) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "public_id", "user_id", "purpose", "email", "code_hash", "attempts", "expires_at", "consumed_at"}).AddRow(9, strings.Repeat("a", 32), 3, recoveryReset, "student@example.com", hash, attempts, expires, consumed)
}
func TestRecoveryConfirmExpiresLimitsAttemptsAndPreventsReuse(t *testing.T) {
	hash, _ := utils.PasswordHash("12345678")
	now := time.Now()
	for _, kind := range []string{"wrong", "expired", "consumed", "attempts"} {
		mock := newTaskTestDB(t)
		mock.ExpectBegin()
		attempts := 0
		var consumed interface{}
		expires := now.Add(time.Minute)
		if kind == "attempts" {
			attempts = 5
		}
		if kind == "expired" {
			expires = now
		}
		if kind == "consumed" {
			consumed = now
		}
		mock.ExpectQuery("SELECT .*FROM `auth_recovery_challenge`.*FOR UPDATE").WillReturnRows(recoveryChallengeRows(hash, now, attempts, consumed, expires))
		if kind == "wrong" {
			mock.ExpectExec("UPDATE `auth_recovery_challenge` SET `attempts`=attempts . 1").WillReturnResult(sqlmock.NewResult(0, 1))
		}
		mock.ExpectCommit() // Wrong-attempt accounting must not be rolled back.
		err := (&AuthRecoveryService{now: func() time.Time { return now }}).Confirm(0, dto.ConfirmRecoveryRequest{ChallengeID: strings.Repeat("a", 32), Code: "00000000", Password: "new-password", ConfirmPassword: "new-password"})
		if !errors.Is(err, errRecoveryCode) {
			t.Fatalf("%s: %v", kind, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
}
func TestRecoveryResetChangesPasswordConsumesCodesAndRevokesSessionsAtomically(t *testing.T) {
	hash, _ := utils.PasswordHash("12345678")
	now := time.Now()
	for _, fail := range []bool{false, true} {
		mock := newTaskTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery("SELECT .*FROM `auth_recovery_challenge`.*FOR UPDATE").WithArgs(strings.Repeat("a", 32), recoveryReset, 1).WillReturnRows(recoveryChallengeRows(hash, now, 0, nil, now.Add(time.Minute)))
		mock.ExpectQuery("SELECT .*FROM `user_account`.*FOR UPDATE").WithArgs(int64(3), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
		mock.ExpectExec("UPDATE `user_account` SET `password`").WillReturnResult(sqlmock.NewResult(0, 1))
		failure := errors.New("fixture-session-write-failed")
		if fail {
			mock.ExpectExec("UPDATE `auth_token_session`").WillReturnError(failure)
			mock.ExpectRollback()
		} else {
			mock.ExpectExec("UPDATE `auth_token_session`").WithArgs(true, sqlmock.AnyArg(), int64(3), false).WillReturnResult(sqlmock.NewResult(0, 2))
			mock.ExpectExec("UPDATE `auth_recovery_challenge`").WithArgs(now, sqlmock.AnyArg(), int64(3)).WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit()
		}
		err := (&AuthRecoveryService{now: func() time.Time { return now }}).Confirm(0, dto.ConfirmRecoveryRequest{ChallengeID: strings.Repeat("a", 32), Code: "12345678", Password: "new-password", ConfirmPassword: "new-password"})
		if fail {
			if !errors.Is(err, failure) {
				t.Fatal(err)
			}
		} else if err != nil {
			t.Fatal(err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
}
func TestRecoveryRequestRateLimitsBothAccountAndIP(t *testing.T) {
	now := time.Now()
	service := &AuthRecoveryService{now: func() time.Time { return now }}
	if !service.allowRequest("account", "ip1") || service.allowRequest("ACCOUNT", "ip2") {
		t.Fatal("account cooldown failed")
	}
	for i := 0; i < 9; i++ {
		if !service.allowRequest(strings.Repeat("x", i+1), "ip1") {
			t.Fatal("early IP limit")
		}
	}
	if service.allowRequest("another-account", "ip1") {
		t.Fatal("IP limit failed")
	}
	now = now.Add(11 * time.Minute)
	if !service.allowRequest("account", "ip1") {
		t.Fatal("expired window not released")
	}
}
func TestRecoveryPasswordAndCodeValidation(t *testing.T) {
	for _, password := range []string{"short", " password123", strings.Repeat("x", 73), strings.Repeat("中", 25)} {
		if validateRecoveryPassword(password, password) == nil {
			t.Fatal("invalid password accepted")
		}
	}
	if validateRecoveryPassword("password123", "different") == nil || validateRecoveryPassword("password123", "password123") != nil {
		t.Fatal("confirmation mismatch")
	}
	for _, code := range []string{"1234567", "123456789", "abcdefgh", "１２３４５６７８"} {
		if validRecoveryCode(code) {
			t.Fatal("invalid code")
		}
	}
}

func TestRecoveryEmailBindingRequiresCurrentPasswordAndOwnChallenge(t *testing.T) {
	hash, _ := utils.PasswordHash("fixture-current-password")
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM `user_account`").WithArgs(int64(3), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "password"}).AddRow(3, hash))
	service := &AuthRecoveryService{enabled: func() bool { return true }, send: func(recoveryEmail) error { t.Fatal("wrong password triggered email"); return nil }}
	if _, err := service.Request(3, dto.RecoveryCodeRequest{Email: "new@example.com", CurrentPassword: "wrong-password"}, "fixture-ip"); err == nil {
		t.Fatal("wrong current password accepted")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	mock = newTaskTestDB(t)
	now := time.Now()
	codeHash, _ := utils.PasswordHash("12345678")
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .*FROM `auth_recovery_challenge`.*FOR UPDATE").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "purpose", "code_hash", "expires_at"}).AddRow(9, 3, recoveryBind, codeHash, now.Add(time.Minute)))
	mock.ExpectCommit()
	if err := (&AuthRecoveryService{}).Confirm(4, dto.ConfirmRecoveryRequest{ChallengeID: strings.Repeat("a", 32), Code: "12345678"}); !errors.Is(err, errRecoveryCode) {
		t.Fatal("other user's binding challenge accepted")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
