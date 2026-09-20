package service

import (
	"testing"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model/dto"
)

func TestEmailSettingsPasswordEncryptionRoundTrip(t *testing.T) {
	service := &EmailSettingsService{baseConfig: config.EmailConfig{EncryptionKey: "test-only-key"}}
	encrypted, err := service.encryptPassword("smtp-app-password")
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == "smtp-app-password" {
		t.Fatal("password must not be stored as plaintext")
	}
	decrypted, err := service.decryptPassword(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != "smtp-app-password" {
		t.Fatalf("unexpected decrypted password: %q", decrypted)
	}
}

func TestValidateEnabledEmailSetting(t *testing.T) {
	request := dto.SaveEmailSettingRequest{Enabled: true, SMTPHost: "smtp.example.com", SMTPPort: 465, FromAddress: "noreply@example.com"}
	if err := validateEmailSetting(request); err != nil {
		t.Fatal(err)
	}
	request.FromAddress = "invalid"
	if err := validateEmailSetting(request); err == nil {
		t.Fatal("expected invalid sender address error")
	}
}

func TestValidateDatabaseBackupEmailSetting(t *testing.T) {
	request := dto.SaveEmailSettingRequest{
		Enabled:         true,
		SMTPHost:        "smtp.example.com",
		SMTPPort:        465,
		FromAddress:     "noreply@example.com",
		BackupEnabled:   true,
		BackupRecipient: "backup@example.com",
	}
	if err := validateEmailSetting(request); err != nil {
		t.Fatal(err)
	}
	request.BackupRecipient = "invalid"
	if err := validateEmailSetting(request); err == nil {
		t.Fatal("expected invalid backup recipient error")
	}
	request.BackupRecipient = "backup@example.com"
	request.Enabled = false
	if err := validateEmailSetting(request); err == nil {
		t.Fatal("expected backup to require the email service")
	}
}
