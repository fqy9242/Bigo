package service

import (
	"strings"
	"testing"
	"time"
)

func TestNextDailyDatabaseBackupRunUsesNoon(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	beforeNoon := time.Date(2026, 9, 20, 11, 59, 0, 0, location)
	if got, want := nextDailyDatabaseBackupRun(beforeNoon), time.Date(2026, 9, 20, 12, 0, 0, 0, location); !got.Equal(want) {
		t.Fatalf("unexpected run time: got %s want %s", got, want)
	}
	afterNoon := time.Date(2026, 9, 20, 12, 1, 0, 0, location)
	if got, want := nextDailyDatabaseBackupRun(afterNoon), time.Date(2026, 9, 21, 12, 0, 0, 0, location); !got.Equal(want) {
		t.Fatalf("unexpected next-day run time: got %s want %s", got, want)
	}
}

func TestDatabaseBackupEmailBodyDescribesAttachedBackup(t *testing.T) {
	generatedAt := time.Date(2026, 9, 22, 12, 0, 0, 0, databaseBackupLocation)
	body := databaseBackupEmailBody(generatedAt, 2*1024*1024)
	if !strings.Contains(body, "作为本邮件附件发送") {
		t.Fatalf("backup email must state that the backup is attached: %q", body)
	}
	if strings.Contains(body, "邮件不附带数据库文件") {
		t.Fatalf("backup email still contains the obsolete no-attachment message: %q", body)
	}
}

func TestBackupSQLLiteralEscapesTextAndPreservesNumbers(t *testing.T) {
	if got, want := backupSQLLiteral([]byte("12.50"), "DECIMAL"), "12.50"; got != want {
		t.Fatalf("unexpected numeric literal: got %q want %q", got, want)
	}
	if got, want := backupSQLLiteral([]byte("O'Reilly\n书"), "TEXT"), "'O\\'Reilly\\n书'"; got != want {
		t.Fatalf("unexpected text literal: got %q want %q", got, want)
	}
	if got, want := backupSQLLiteral([]byte{0x00, 0xff}, "BLOB"), "X'00FF'"; got != want {
		t.Fatalf("unexpected binary literal: got %q want %q", got, want)
	}
}
