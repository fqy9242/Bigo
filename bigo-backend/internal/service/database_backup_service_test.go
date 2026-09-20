package service

import (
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

func TestDatabaseBackupTimeReachedAtNoon(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	if databaseBackupTimeReached(time.Date(2026, 9, 20, 11, 59, 59, 0, location)) {
		t.Fatal("backup must not run before noon")
	}
	if !databaseBackupTimeReached(time.Date(2026, 9, 20, 12, 0, 0, 0, location)) {
		t.Fatal("backup should run at noon")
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
