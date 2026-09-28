package service

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func TestReadStoredPaperAnswerImagesPreservesPageOrder(t *testing.T) {
	images := []model.PaperGradeImage{
		{PageIndex: 1, OriginalName: "page-1.png", ObjectKey: "first", ContentType: "image/png"},
		{PageIndex: 2, OriginalName: "page-2.png", ObjectKey: "second", ContentType: "image/png"},
	}
	opened := make([]string, 0, len(images))
	openFile := func(objectKey string) (io.ReadCloser, error) {
		opened = append(opened, objectKey)
		return io.NopCloser(bytes.NewReader([]byte("stored-" + objectKey))), nil
	}

	originals, enhanced, uploads, err := readStoredPaperAnswerImagesWithOpener(images, openFile)
	if err != nil {
		t.Fatalf("expected stored images to load: %v", err)
	}
	if len(originals) != 2 || len(enhanced) != 2 || len(uploads) != 2 {
		t.Fatalf("unexpected prepared image counts: %d %d %d", len(originals), len(enhanced), len(uploads))
	}
	if opened[0] != "first" || opened[1] != "second" {
		t.Fatalf("expected page order to be preserved, got %#v", opened)
	}
	if uploads[0].PageIndex != 1 || uploads[1].PageIndex != 2 {
		t.Fatalf("unexpected upload page indexes: %#v", uploads)
	}
}

func TestReadStoredPaperAnswerImagesRejectsMoreThanEightPages(t *testing.T) {
	images := make([]model.PaperGradeImage, 9)
	_, _, _, err := readStoredPaperAnswerImagesWithOpener(
		images,
		func(string) (io.ReadCloser, error) {
			t.Fatal("opener should not run when the page limit is exceeded")
			return nil, nil
		},
	)
	if err == nil {
		t.Fatal("expected more than eight pages to be rejected")
	}
}

func TestChangedReliablePaperGradeItemsSkipsSameRegradeResult(t *testing.T) {
	previous := dto.PaperGradeResultVO{Items: []dto.PaperGradeQuestionVO{
		{QuestionID: 1, Correct: true, Confidence: 95, RecognizedAnswer: "A"},
		{QuestionID: 2, Correct: false, Confidence: 90, RecognizedAnswer: "B"},
		{QuestionID: 3, Correct: false, Confidence: 40, RecognizedAnswer: "C"},
	}}
	encoded, err := json.Marshal(previous)
	if err != nil {
		t.Fatal(err)
	}
	next := []dto.PaperGradeQuestionVO{
		{QuestionID: 1, Correct: true, Confidence: 96, RecognizedAnswer: "A"},
		{QuestionID: 2, Correct: true, Confidence: 92, RecognizedAnswer: "A"},
		{QuestionID: 3, Correct: false, Confidence: 85, RecognizedAnswer: "C"},
	}

	changed := changedReliablePaperGradeItems(string(encoded), next)
	if len(changed) != 2 || changed[0].QuestionID != 2 || changed[1].QuestionID != 3 {
		t.Fatalf("expected only changed or newly reliable results, got %#v", changed)
	}
}
