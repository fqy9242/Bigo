package service

import (
	"testing"

	"bigo-backend-go/internal/model/dto"
)

func TestDriveSettingsUseConfiguredRuntimeLimits(t *testing.T) {
	service := &DriveSettingsService{}
	service.Apply(500*megabyte, 2048*megabyte)
	if service.MaxFileBytes() != 500*megabyte || service.UserQuotaBytes() != 2048*megabyte {
		t.Fatal("expected configured drive limits")
	}
}

func TestValidateDriveSettings(t *testing.T) {
	if err := validateDriveSetting(dto.SaveDriveSettingRequest{MaxFileSizeMB: 500, UserQuotaMB: 1024}); err != nil {
		t.Fatal(err)
	}
	if err := validateDriveSetting(dto.SaveDriveSettingRequest{MaxFileSizeMB: 0, UserQuotaMB: 1024}); err == nil {
		t.Fatal("expected invalid maximum file size")
	}
}
