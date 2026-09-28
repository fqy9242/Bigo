package service

import (
	"testing"

	"bigo-backend-go/internal/model/dto"
)

func TestBuildDailyNoteRejectsInvalidDate(t *testing.T) {
	_, err := buildDailyNote(1, dtoSaveDailyNote("2026-02-30", "标题", "内容"))
	if err == nil {
		t.Fatal("expected invalid date error")
	}
}

func TestBuildDailyNoteTrimsAndValidatesContent(t *testing.T) {
	note, err := buildDailyNote(1, dtoSaveDailyNote(" 2026-09-28 ", " 标题 ", " 内容 "))
	if err != nil {
		t.Fatal(err)
	}
	if note.Title != "标题" || note.Content != "内容" {
		t.Fatalf("unexpected normalized note: %#v", note)
	}
}

func dtoSaveDailyNote(date, title, content string) dto.SaveDailyNoteRequest {
	return dto.SaveDailyNoteRequest{
		NoteDate: date,
		Title:    title,
		Content:  content,
	}
}
