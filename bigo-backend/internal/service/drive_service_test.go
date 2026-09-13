package service

import "testing"

func TestNormalizeLearningDriveFilename(t *testing.T) {
	name, err := normalizeLearningDriveFilename(`C:\fakepath\408-notes.pdf`)
	if err != nil {
		t.Fatal(err)
	}
	if name != "408-notes.pdf" {
		t.Fatalf("unexpected filename: %q", name)
	}
}

func TestNormalizeLearningDriveFilenameRejectsEmptyName(t *testing.T) {
	if _, err := normalizeLearningDriveFilename(" "); err == nil {
		t.Fatal("expected an invalid filename error")
	}
}

func TestLearningDriveFileLimitIsThreeHundredMegabytes(t *testing.T) {
	const expected int64 = 300 * 1024 * 1024
	if MaxLearningDriveFileBytes != expected {
		t.Fatalf("expected file limit %d, got %d", expected, MaxLearningDriveFileBytes)
	}
}
